import fs from 'node:fs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';

const root = process.argv[2];
if(!root) throw new Error('Pass the extracted Web client directory.');

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const logoParts = ['voltra-logo-00.b64', 'voltra-logo-01.b64', 'voltra-logo-02.b64'];
const encodedLogo = logoParts.map((name) => fs.readFileSync(path.join(scriptDir, 'brand', name), 'utf8').trim()).join('');
const logoBytes = Buffer.from(encodedLogo, 'base64');
const expectedLogoSha256 = '7a9c9d593e03d1e9a8560a57eeb9944e1a1e46e63de3aae37b419154f6f7ba61';
const actualLogoSha256 = (await import('node:crypto')).createHash('sha256').update(logoBytes).digest('hex');
if(logoBytes.length !== 8432 || actualLogoSha256 !== expectedLogoSha256 || logoBytes.toString('ascii', 0, 4) !== 'RIFF' || logoBytes.toString('ascii', 8, 12) !== 'WEBP') {
  throw new Error('VOLTRA logo resource failed integrity validation.');
}
const imageDir = path.join(root, 'public/assets/img');
fs.mkdirSync(imageDir, {recursive: true});
fs.writeFileSync(path.join(imageDir, 'voltra-logo.webp'), logoBytes);

function replaceOnce(file, oldText, newText, label) {
  const filePath = path.join(root, file);
  const source = fs.readFileSync(filePath, 'utf8');
  const count = source.split(oldText).length - 1;
  if(count !== 1) throw new Error('Patch "' + label + '" expected exactly one match in ' + file + ', found ' + count + '.');
  fs.writeFileSync(filePath, source.replace(oldText, newText), 'utf8');
}

// The login header uses a raster image, not the upstream SVG symbol.
replaceOnce(
  'src/pages/cards/SignInCard.tsx',
  `            <svg class={styles.logo} xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 160">
                <use href="#telesrv-logo"/>
              </svg>`,
  `            <img class={styles.logo} src="/assets/img/voltra-logo.webp" alt="VOLTRA" />`,
  'Use the VOLTRA image in the sign-in card'
);

replaceOnce(
  'src/pages/authFlow.module.scss',
  `.logo {
  width: 100%;
  height: 100%;
  fill: var(--primary-color);
}`,
  `.logo {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
  border-radius: 22%;
}`,
  'Style the raster VOLTRA sign-in mark'
);

// The normal Telegram service account is user 777000. Render the same VOLTRA
// image through the common avatar pipeline so it appears in chats, profiles,
// search results and message headers.
replaceOnce(
  'src/components/avatarNew.tsx',
  `    if(!middleware()) {
      return;
    }

    if(peerId !== NULL_PEER_ID && peerId.isUser() && (peer as User.user)?.pFlags?.deleted) {`,
  `    if(!middleware()) {
      return;
    }

    if(peerId && peerId.isUser() && peerId.toUserId() === 777000) {
      _setMedia(<img class="avatar-photo voltra-system-avatar" src="/assets/img/voltra-logo.webp" alt="VOLTRA" />);
      return;
    }

    if(peerId !== NULL_PEER_ID && peerId.isUser() && (peer as User.user)?.pFlags?.deleted) {`,
  'Use the VOLTRA logo for the system account avatar'
);

// Replace the SVG sprite too: every remaining #telesrv-logo <use> now renders
// the supplied bitmap, without changing unrelated SVG icons.
replaceOnce(
  'index.html',
  `<g id="telesrv-logo">
          <rect x="8" y="8" width="144" height="144" rx="40" fill="#6558E8"/>
          <path d="M44 57h68c9 0 16 7 16 16s-7 16-16 16H87c-10 0-18 8-18 18v25" fill="none" stroke="#FFF" stroke-width="16" stroke-linecap="round" stroke-linejoin="round"/>
          <path d="M43 87h27" fill="none" stroke="#FFF" stroke-width="16" stroke-linecap="round"/>
          <circle cx="42" cy="87" r="12" fill="#27C7A5" stroke="#FFF" stroke-width="5"/>
        </g>`,
  `<g id="telesrv-logo">
          <image href="assets/img/voltra-logo.webp" x="0" y="0" width="160" height="160" preserveAspectRatio="xMidYMid meet"/>
        </g>`,
  'Replace the shared logo sprite with the supplied VOLTRA image'
);

// Point browser tabs and pinned app icon at the same supplied asset.
replaceOnce(
  'index.html',
  `    <link rel="apple-touch-icon" sizes="180x180" href="assets/img/apple-touch-icon.png?v=jw3mK7G9Ry">
    <link rel="icon" type="image/png" sizes="16x16" href="assets/img/favicon-16x16.png?v=jw3mK7G9Ry">
    <link rel="icon" type="image/png" sizes="32x32" href="assets/img/favicon-32x32.png?v=jw3mK7G9Ry">
    <link rel="icon" type="image/png" sizes="192x192" href="assets/img/android-chrome-192x192.png?v=jw3mK7G9Ry">
    <link rel="alternate icon" href="assets/img/favicon.ico?v=jw3mK7G9Ry" type="image/x-icon">`,
  `    <link rel="apple-touch-icon" href="assets/img/voltra-logo.webp">
    <link rel="icon" type="image/webp" href="assets/img/voltra-logo.webp">
    <link rel="alternate icon" href="assets/img/voltra-logo.webp" type="image/webp">`,
  'Use the VOLTRA image as browser and home-screen icon'
);

const manifestPath = path.join(root, 'public/site.webmanifest');
if(fs.existsSync(manifestPath)) {
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  manifest.name = 'VOLTRA';
  manifest.short_name = 'VOLTRA';
  manifest.description = 'Private messaging on VOLTRA.';
  manifest.icons = [{
    src: 'assets/img/voltra-logo.webp',
    sizes: 'any',
    type: 'image/webp',
    purpose: 'any'
  }, ...(manifest.icons || [])];
  fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2) + '\\n', 'utf8');
}

console.log('[VOLTRA] Applied raster logo to sign-in, shared SVG logo sprite, system avatar and browser app icon.');
