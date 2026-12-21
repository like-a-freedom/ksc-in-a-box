"""Build unsigned Linux candidates from HEAD. No registry writes or KSC access."""

from contextlib import ExitStack
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile

BINARY = "ksc-api-adapter"
BUNDLE = "etc/ssl/certs/ca-certificates.crt"
NOTICES = "NOTICES.txt"
GO_FLAGS = ["-mod=readonly", "-trimpath", "-buildvcs=false"]


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def verify_context(src):
    """Test BuildKit's effective ignore rules before compiling either platform."""
    if (src / "Dockerfile.dockerignore").exists():
        raise ValueError("the Dockerfile must use the shared .dockerignore")
    expected = {
        p.relative_to(src).as_posix() for p in src.rglob("*.go")
        if not p.name.endswith("_test.go") and not p.is_relative_to(src / "internal/kscapitest")
    } | {"go.mod", NOTICES}
    data = subprocess.check_output(
        ["docker", "buildx", "build", "--progress=quiet", "--output", "type=tar,dest=-",
         "--file", "-", "."], cwd=src, input=b"FROM scratch\nCOPY . /\n",
    )
    with tarfile.open(fileobj=io.BytesIO(data)) as archive:
        actual = {entry.name for entry in archive if not entry.isdir()}
    if actual != expected:
        raise ValueError(f"build context mismatch: missing {sorted(expected - actual)}, "
                         f"unexpected {sorted(actual - expected)}")


def read_image(data):
    """Check all saved layers, even files that a later layer would remove."""
    files = {}
    with tarfile.open(fileobj=io.BytesIO(data)) as saved:
        manifest, = json.load(saved.extractfile("manifest.json"))
        for path in manifest["Layers"]:
            with tarfile.open(fileobj=saved.extractfile(path)) as layer:
                for member in layer:
                    if member.isdir() and member.name in {"etc", "etc/ssl", "etc/ssl/certs"}:
                        continue
                    name = member.name
                    if not member.isfile() or name not in {BINARY, BUNDLE, NOTICES} or name in files:
                        raise ValueError(f"unexpected image entry {name!r}")
                    if member.size == 0 or member.mode != (0o755 if name == BINARY else 0o644):
                        raise ValueError(f"empty image file or wrong permissions for {name}")
                    files[name] = layer.extractfile(member).read()
    if files.keys() != {BINARY, BUNDLE, NOTICES}:
        raise ValueError("image must contain the adapter, notices and CA bundle")
    if files[NOTICES] != Path(__file__).resolve().parents[1].joinpath(NOTICES).read_bytes():
        raise ValueError("unexpected license notices")
    return files[BINARY], files[BUNDLE]


def archive_binary(path, binary):
    with path.open("xb") as target, gzip.GzipFile(
        filename="", mode="wb", fileobj=target, mtime=0, compresslevel=9
    ) as compressed, tarfile.open(fileobj=compressed, mode="w") as archive:
        info = tarfile.TarInfo(BINARY)
        info.size = len(binary)
        info.mode = 0o755
        archive.addfile(info, io.BytesIO(binary))
        notices = (Path(__file__).resolve().parents[1] / NOTICES).read_bytes()
        info = tarfile.TarInfo(NOTICES)
        info.size = len(notices)
        info.mode = 0o644
        archive.addfile(info, io.BytesIO(notices))


def command(*args, **kwargs):
    return subprocess.check_output(args, **kwargs).decode().strip()


def build_platform(src, out, rev, epoch, arch):
    platform = "linux/" + arch
    tag = f"{BINARY}:local-{rev[:12]}-{arch}"
    print(f"Checking {platform} from {rev[:12]}", flush=True)
    build = [
        "docker", "buildx", "build", "--platform", platform, "--load", "--quiet",
        "--no-cache", "--provenance=false", "--build-arg", f"SOURCE_DATE_EPOCH={epoch}",
        "--label", f"org.opencontainers.image.revision={rev}", ".",
    ]
    first = command(*build, cwd=src)
    if first != command(*build, cwd=src):
        raise ValueError(f"{platform} image IDs differ between uncached builds")
    actual, image_id = command(
        "docker", "image", "inspect", "--format", "{{.Os}}/{{.Architecture}} {{.Id}}", first
    ).split()
    if actual != platform:
        raise ValueError(f"expected {platform}, built {actual}")
    binary, bundle = read_image(subprocess.check_output(["docker", "image", "save", image_id]))

    # Compare against a separate host build, outside the Docker build context.
    local = out.parent / f"check-{arch}"
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
               GOFLAGS="", CGO_ENABLED="0", GOOS="linux", GOARCH=arch)
    command("go", "build", *GO_FLAGS, "-o", local, f"./cmd/{BINARY}", cwd=src, env=env)
    if local.read_bytes() != binary:
        raise ValueError(f"{platform} host binary differs from the image")
    archive_binary(out / f"{BINARY}-linux-{arch}.tar.gz", binary)
    return {
        "tag": tag, "image_id": image_id, "binary_sha256": sha256(binary),
        "ca_bundle_sha256": sha256(bundle),
    }


def tagged_image(tag):
    return command("docker", "image", "ls", "--no-trunc", "--quiet", tag)


def undo_tag(tag, image_id):
    if tagged_image(tag) == image_id:
        command("docker", "image", "rm", tag)


def finalize(out, destination, platforms):
    """Check all names first. Undo only tags created by this invocation."""
    pending = {}
    for details in platforms.values():
        tag, image_id = details["tag"], details["image_id"]
        existing = tagged_image(tag)
        if existing and existing != image_id:
            raise ValueError(f"refusing to replace existing tag {tag}")
        if not existing:
            pending[tag] = image_id
    with ExitStack() as rollback:
        for tag, image_id in pending.items():
            command("docker", "image", "tag", image_id, tag)
            rollback.callback(undo_tag, tag, image_id)
        out.rename(destination)
        rollback.pop_all()


def main():
    os.chdir(Path(__file__).resolve().parents[1])
    revision, epoch = command("git", "show", "-s", "--format=%H %ct", "HEAD").split()
    subprocess.run(["git", "diff", "--quiet", "HEAD", "--", "."], check=True)
    dist = Path("dist").resolve()
    dist.mkdir(exist_ok=True)
    destination = dist / revision[:12]
    if destination.exists():
        raise SystemExit(f"output already exists: {destination}")

    # Keep the second source tree outside the checkout so concurrent package
    # scans never see it. Only stage artifacts on the destination filesystem.
    with tempfile.TemporaryDirectory() as work, tempfile.TemporaryDirectory(dir=dist) as stage:
        src, out = Path(work) / "src", Path(stage) / "out"
        out.mkdir()
        tracked = subprocess.check_output(["git", "archive", "--format=tar", revision])
        with tarfile.open(fileobj=io.BytesIO(tracked)) as archive:
            archive.extractall(src, filter="data")
        verify_context(src)
        platforms = {
            "linux/" + arch: build_platform(src, out, revision, epoch, arch)
            for arch in ("amd64", "arm64")
        }
        (out / "openapi.yaml").write_bytes((src / "docs/openapi.yaml").read_bytes())
        metadata = {
            "revision": revision, "source_date_epoch": int(epoch), "signed": False,
            "go": command("go", "env", "GOVERSION", cwd=src, env=dict(os.environ, GOTOOLCHAIN="local")),
            "go_flags": GO_FLAGS, "cgo_enabled": False, "platforms": platforms,
            "dockerfile_sha256": sha256((src / "Dockerfile").read_bytes()),
        }
        (out / "build.json").write_text(json.dumps(metadata, indent=2, sort_keys=True) + "\n")
        checksums = "".join(f"{sha256(p.read_bytes())}  {p.name}\n" for p in sorted(out.iterdir()))
        (out / "SHA256SUMS").write_text(checksums)
        finalize(out, destination, platforms)
        for details in platforms.values():
            print(f"{details['tag']} {details['image_id']}")
        print(f"Unsigned local artifacts in {destination}")


if __name__ == "__main__":
    main()
