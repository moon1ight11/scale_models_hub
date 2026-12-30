import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

export function loadEnv() {
    const file = path.join(root, '.env');
    const env = {};
    if (!fs.existsSync(file)) return env;

    for (const line of fs.readFileSync(file, 'utf8').split(/\r?\n/)) {
        const m = line.match(/^\s*([\w.]+)\s*=\s*(.*)\s*$/);
        if (!m) continue;
        let value = m[2].trim();
        if (
            (value.startsWith('"') && value.endsWith('"')) ||
            (value.startsWith("'") && value.endsWith("'"))
        ) {
            value = value.slice(1, -1);
        }
        env[m[1]] = value;
    }
    return env;
}

export function resolveApiUrl(env) {
    return process.env.VITE_API_URL || env.VITE_API_URL || '/api';
}

export function buildDefines(nodeEnv, env) {
    return {
        'process.env.NODE_ENV': JSON.stringify(nodeEnv),
        'import.meta.env.VITE_API_URL': JSON.stringify(resolveApiUrl(env)),
    };
}
