const { chromium } = require('playwright');
(async()=> {
 const url = new URL(process.env.TEST_CONSOLE_URL);
 if (url.protocol !== 'https:') throw new Error('TEST_CONSOLE_URL must use HTTPS');
 const args = ['--no-sandbox'];
 const rules = [];
 // A browser container has its own loopback. Resolve local lab aliases through
 // Docker DNS so Chromium can exercise the same URLs as a browser on the host.
 for (const host of new Set([url.hostname, process.env.TEST_SERVER_ADDRESS].filter(Boolean))) {
 if (host.endsWith('.localhost')) {
 const { address } = await require('dns').promises.lookup(host, {family:4});
 rules.push(`MAP ${host} ${address}`);
 }
 }
 if (rules.length) args.push('--host-resolver-rules=' + rules.join(', '));
 const browser = await chromium.launch({executablePath:'/usr/bin/chromium', args});
 const context = await browser.newContext({ignoreHTTPSErrors:true});
 const page = await context.newPage();
 await page.goto(url.href, {waitUntil:'networkidle', timeout:60000});
 const username = process.env.TEST_USERNAME || 'kscadmin';
 if (!['kscadmin', 'kscmfaadmin'].includes(username)) throw new Error('Unsupported test account');
 await page.locator('input[name=email]').fill(username);
 await page.locator('input[name=password]').fill(require('fs').readFileSync('/run/secrets/' + (username === 'kscmfaadmin' ? 'mfa_admin_password' : 'admin_password'),'utf8').trim());
 await page.getByRole('button',{name:'Sign in',exact:true}).click();
 await page.waitForLoadState('networkidle');
 const requireMfa = process.env.TEST_REQUIRE_MFA === 'yes';
 if (requireMfa) {
 const config=JSON.parse(require('fs').readFileSync('/run/secrets/' + (username === 'kscmfaadmin' ? 'mfa_admin_totp.json' : 'admin_totp.json'),'utf8'));
 const alphabet='ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'; let bits='';
 for (const c of config.secret.toUpperCase().replace(/=+$/,'')) bits+=alphabet.indexOf(c).toString(2).padStart(5,'0');
 const key=Buffer.from((bits.match(/.{8}/g)||[]).map(b=>parseInt(b,2)));
 const counter=Buffer.alloc(8); counter.writeBigUInt64BE(BigInt(Math.floor(Date.now()/1000/config.period)));
 const hash=require('crypto').createHmac(config.algorithm,key).update(counter).digest();
 const offset=hash[hash.length-1]&15;
 const otp=((hash.readUInt32BE(offset)&0x7fffffff)%10**config.digits).toString().padStart(config.digits,'0');
 await page.locator('input[name=securityCode]').fill(otp);
 await page.getByRole('button',{name:'Sign in',exact:true}).click();
 await page.waitForLoadState('networkidle');
 }
 console.log('URL',new URL(page.url()).origin+new URL(page.url()).pathname);
 const body = await page.locator('body').innerText();
 if (!body.includes(username) || !body.includes('Console navigation') || !body.includes('Monitoring')) throw new Error('Authenticated console dashboard was not reached');
 console.log('PASS: IAM ' + (requireMfa ? 'password + TOTP' : 'password-only') + ' -> authenticated KSC Web Console dashboard');
 await browser.close();
})().catch(e=>{console.error(e.message);process.exit(1)});
