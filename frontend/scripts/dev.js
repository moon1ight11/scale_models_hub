import esbuild from 'esbuild';
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { loadEnv, buildDefines } from './env.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(__dirname, '..');
const env = loadEnv();
const PORT = Number(process.env.PORT || 3000);
const API_TARGET = process.env.API_TARGET || 'http://localhost:8080';

fs.mkdirSync(path.join(root, 'dist'), { recursive: true });
// Копируем всю статику из public (index.html, favicon.svg и т.д.) в dist
fs.cpSync(path.join(root, 'public'), path.join(root, 'dist'), { recursive: true });

const ctx = await esbuild.context({
    entryPoints: [path.join(root, 'src/main.jsx')],
    bundle: true,
    outdir: path.join(root, 'dist'),
    format: 'esm',
    sourcemap: true,
    loader: { '.js': 'jsx', '.jsx': 'jsx' },
    jsx: 'automatic',
    define: buildDefines('development', env),
    logLevel: 'info',
});
await ctx.watch();

const MIME = {
    '.html': 'text/html; charset=utf-8',
    '.js': 'text/javascript; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.json': 'application/json; charset=utf-8',
    '.svg': 'image/svg+xml',
    '.png': 'image/png',
    '.ico': 'image/x-icon',
};

const server = http.createServer(async (req, res) => {
    if (req.url.startsWith('/api') || req.url.startsWith('/uploads')) {
        try {
            const target = new URL(req.url, API_TARGET);
            const chunks = [];
            for await (const c of req) chunks.push(c);
            const body = chunks.length ? Buffer.concat(chunks) : undefined;

            const upstream = await fetch(target, {
                method: req.method,
                headers: { ...req.headers, host: target.host },
                body: ['GET', 'HEAD'].includes(req.method) ? undefined : body,
                redirect: 'manual',
            });

            const headers = {};
            const setCookies = [];
            upstream.headers.forEach((v, k) => {
                if (k.toLowerCase() === 'set-cookie') {
                    setCookies.push(v);
                } else {
                    headers[k] = v;
                }
            });
            if (setCookies.length) headers['set-cookie'] = setCookies;

            res.writeHead(upstream.status, headers);
            res.end(Buffer.from(await upstream.arrayBuffer()));
        } catch (e) {
            res.writeHead(502, { 'content-type': 'application/json' });
            res.end(JSON.stringify({ error: { code: 'BAD_GATEWAY', message: String(e) } }));
        }
        return;
    }

    const urlPath = decodeURIComponent(req.url.split('?')[0]);
    let filePath = path.join(root, 'dist', urlPath === '/' ? 'index.html' : urlPath);
    if (!filePath.startsWith(path.join(root, 'dist'))) {
        res.writeHead(403);
        res.end();
        return;
    }
    if (!fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) {
        filePath = path.join(root, 'dist/index.html');
    }
    const ext = path.extname(filePath);
    res.writeHead(200, { 'content-type': MIME[ext] || 'application/octet-stream' });
    fs.createReadStream(filePath).pipe(res);
});

server.listen(PORT, () => {
    console.log(`[dev] http://localhost:${PORT}  (API → ${API_TARGET})`);
});
