"""Create a local preview with offline signing; never publishes artifacts or transparency entries."""

import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile

from build_candidate import BINARY, BUNDLE, command, sha256

VERSION = "v0.2.0"


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n")


def verify(directory, public_key):
    """Trust comes from the operator-supplied key, not the bundled public key."""
    subprocess.run([
        "cosign", "verify-blob", "--key", str(public_key),
        "--bundle", str(directory / "SHA256SUMS.sigstore.json"),
        "--rekor-threshold=0", "--timestamp-threshold=0", str(directory / "SHA256SUMS"),
    ], check=True)
    check_inventory(directory, signed=True)


def check_inventory(directory, *, signed=False):
    excluded = {"SHA256SUMS"}
    if signed:
        excluded.add("SHA256SUMS.sigstore.json")
    if any((directory / name).is_symlink() for name in excluded):
        raise ValueError("unexpected symlink in manifest files")
    entries = (directory / "SHA256SUMS").read_text().splitlines()
    names = set()
    for entry in entries:
        digest, name = entry.split("  ", 1)
        if name in {"", ".", ".."} or Path(name).name != name or name in names:
            raise ValueError("unsafe or duplicate checksum entry")
        artifact = directory / name
        if artifact.is_symlink() or not artifact.is_file():
            raise ValueError(f"not a regular artifact: {name}")
        names.add(name)
        if sha256((directory / name).read_bytes()) != digest:
            raise ValueError(f"checksum mismatch for {name}")
    expected = {p.name for p in directory.iterdir()} - excluded
    if names != expected:
        raise ValueError("checksum inventory does not match preview contents")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--key", type=Path, help="external local-test Cosign private key")
    parser.add_argument("--public-key", type=Path, required=True, help="independently trusted public key")
    parser.add_argument("--verify", type=Path, help="verify an existing preview without building")
    args = parser.parse_args()
    public_key = args.public_key.resolve(strict=True)
    if args.verify:
        verify(args.verify.resolve(strict=True), public_key)
        return
    if not args.key:
        parser.error("--key is required when preparing a preview")
    private_key = args.key.resolve(strict=True)
    root = Path(__file__).resolve().parents[1]
    if private_key.is_relative_to(root):
        parser.error("the signing key must be outside the repository")
    os.chdir(root)
    syft_version = command("syft", "version", "-o", "json")
    cosign_version = command("cosign", "version", "--json")
    if json.loads(syft_version)["version"] != "1.58.0":
        raise ValueError("requires Syft 1.58.0")
    if json.loads(cosign_version)["gitVersion"] != "v3.1.7":
        raise ValueError("requires Cosign v3.1.7")
    command("git", "diff", "--exit-code", "HEAD", "--", ".")
    revision = command("git", "rev-parse", "HEAD")
    candidate = root / "dist" / revision[:12]
    destination = root / "dist" / f"{revision[:12]}-{VERSION}-local-preview"
    if destination.exists():
        raise SystemExit(f"output already exists: {destination}")
    if not candidate.exists():
        subprocess.run([os.sys.executable, "-B", "scripts/build_candidate.py"], check=True)
    check_inventory(candidate)
    expected = {"build.json", "openapi.yaml", "SHA256SUMS",
                *(f"{BINARY}-linux-{arch}.tar.gz" for arch in ("amd64", "arm64"))}
    if {p.name for p in candidate.iterdir()} != expected:
        raise ValueError("unexpected candidate files")
    metadata = json.loads((candidate / "build.json").read_text())
    if metadata["revision"] != revision:
        raise ValueError("candidate source does not match HEAD")
    with tempfile.TemporaryDirectory(dir=root / "dist") as work:
        out = Path(work) / "preview"
        shutil.copytree(candidate, out, symlinks=True)
        check_inventory(out)
        (out / "SHA256SUMS").unlink()
        for platform, image in metadata["platforms"].items():
            arch = platform.split("/")[1]
            # Scan the distribution's exact executable and immutable local image.
            with tempfile.TemporaryDirectory() as binaries:
                with tarfile.open(out / f"{BINARY}-linux-{arch}.tar.gz") as archive:
                    archive.extractall(binaries, filter="data")
                subprocess.run(["syft", "scan", f"file:{binaries}/{BINARY}",
                                "--source-name", f"{BINARY}-{VERSION}-{arch}",
                                "-o", f"spdx-json={out}/binary-{arch}.spdx.json"], check=True)
            subprocess.run(["syft", "scan", f"docker:{image['image_id']}",
                            "--source-name", f"{BINARY}-{VERSION}-image-{arch}",
                            "-o", f"spdx-json={out}/image-{arch}.spdx.json"], check=True)
            # Scratch carries a standalone CA bundle without an OS package database.
            # Syft catalogs package-associated files; include this remaining file explicitly.
            sbom_path = out / f"image-{arch}.spdx.json"
            sbom = json.loads(sbom_path.read_text())
            sbom["creationInfo"]["creators"].append("Tool: ksc-api-adapter-prepare-preview-" + VERSION)
            bundle_id = "SPDXRef-File-ca-certificates-bundle"
            sbom.setdefault("files", []).append({
                "SPDXID": bundle_id, "fileName": "/" + BUNDLE, "fileTypes": ["TEXT"],
                "checksums": [{"algorithm": "SHA256", "checksumValue": image["ca_bundle_sha256"]}],
                "licenseConcluded": "NOASSERTION", "licenseInfoInFiles": ["NOASSERTION"],
                "copyrightText": "NOASSERTION",
                "comment": "Standalone trust bundle copied from the digest-pinned Go Alpine builder; no OS package database ships in scratch.",
            })
            root_id, = [r["relatedSpdxElement"] for r in sbom["relationships"]
                        if r["spdxElementId"] == "SPDXRef-DOCUMENT" and r["relationshipType"] == "DESCRIBES"]
            sbom["relationships"].append({"spdxElementId": root_id,
                                          "relationshipType": "CONTAINS", "relatedSpdxElement": bundle_id})
            write_json(sbom_path, sbom)
        write_json(out / "release.json", {
            "version": VERSION, "release_status": "local-test-preview-unpublished",
            "rest_major": "v1", "go_module_version": VERSION,
            "source_revision": revision, "tested_ksc_builds": ["17.0.0.3992"],
            "specification_sha256": sha256((out / "openapi.yaml").read_bytes()),
            "signer": "operator-supplied local test key; not a production release identity",
            "platforms": metadata["platforms"],
            "tools": {"syft": json.loads(syft_version),
                      "cosign": json.loads(cosign_version)},
        })
        shutil.copyfile(public_key, out / "local-test.pub")
        subprocess.run(["cosign", "signing-config", "create", "--out",
                        str(out / "offline-signing-config.json")], check=True)
        subjects = [{"name": p.name, "digest": {"sha256": sha256(p.read_bytes())}}
                    for p in sorted(out.iterdir())]
        subjects.extend({"name": "local-image:" + platform,
                         "digest": {"sha256": image["image_id"].removeprefix("sha256:")}}
                        for platform, image in metadata["platforms"].items())
        write_json(out / "provenance.json", {
            "_type": "https://in-toto.io/Statement/v1", "subject": subjects,
            "predicateType": "https://slsa.dev/provenance/v1",
            "predicate": {
                "buildDefinition": {
                    "buildType": "https://ksc-api-adapter.invalid/local-preview/v1",
                    "externalParameters": {"version": VERSION},
                    "resolvedDependencies": [{"uri": "git+local:ksc-in-a-box#adapter",
                                              "digest": {"gitCommit": revision}}],
                    "internalParameters": {"build_manifest": "build.json"}},
                "runDetails": {"builder": {"id": "local-operator-test-builder"}},
            },
        })
        (out / "SHA256SUMS").write_text("".join(
            f"{sha256(p.read_bytes())}  {p.name}\n" for p in sorted(out.iterdir())))
        subprocess.run(["cosign", "sign-blob", "--yes", "--key", str(private_key),
                        "--signing-config", str(out / "offline-signing-config.json"),
                        "--bundle", str(out / "SHA256SUMS.sigstore.json"),
                        str(out / "SHA256SUMS")], check=True)
        verify(out, public_key)
        out.rename(destination)
    print(destination)


if __name__ == "__main__":
    main()
