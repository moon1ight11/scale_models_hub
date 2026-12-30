import esbuild from 'esbuild';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { loadEnv, buildDefines } from './env.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(__dirname, '..');

const env = loadEnv();

fs.rmSync(path.join(root, 'dist'), { recursive: true, force: true });
fs.mkdirSync(path.join(root, 'dist'), { recursive: true });
fs.copyFileSync(path.join(root, 'public/index.html'), path.join(root, 'dist/index.html'));

await esbuild.build({
    entryPoints: [path.join(root, 'src/main.jsx')],
    bundle: true,
    outdir: path.join(root, 'dist'),
    format: 'esm',
    minify: true,
    sourcemap: true,
    loader: { '.js': 'jsx', '.jsx': 'jsx' },
    jsx: 'automatic',
    define: buildDefines('production', env),
    logLevel: 'info',
});
