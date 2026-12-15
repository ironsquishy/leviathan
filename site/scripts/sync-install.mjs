// Copies the canonical installer (../scripts/install.sh) into public/ so the
// site serves it at /install.sh. One source of truth, two download paths.
import { copyFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const src = fileURLToPath(new URL('../../scripts/install.sh', import.meta.url));
const dest = fileURLToPath(new URL('../public/install.sh', import.meta.url));
copyFileSync(src, dest);
console.log('synced install.sh -> public/install.sh');
