// Single place to change once a domain is chosen.
export const SITE_URL = process.env.SITE_URL ?? 'https://leviathan.example';
export const REPO = 'ironsquishy/leviathan';
export const REPO_URL = `https://github.com/${REPO}`;
export const INSTALL_URL = `${REPO_URL}/releases/latest/download/install.sh`;
export const INSTALL_CMD = `curl -fsSL ${INSTALL_URL} | sh`;
