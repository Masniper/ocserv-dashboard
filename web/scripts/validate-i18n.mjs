/**
 * Validates dashboard locale JSON files against vue-i18n v11 message syntax.
 * Fails the build when a string uses reserved characters incorrectly (e.g. bare "@").
 *
 * Safe in UI copy: write "at-sign" instead of "@", or use {'@'} only when you
 * truly need a literal at-sign with interpolation.
 */
import { createI18n } from 'vue-i18n';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const localesDir = path.join(__dirname, '../src/locales');

const files = fs.readdirSync(localesDir).filter((f) => f.endsWith('.json'));
const errors = [];

for (const file of files) {
    const data = JSON.parse(fs.readFileSync(path.join(localesDir, file), 'utf8'));
    const i18n = createI18n({
        legacy: false,
        locale: 'check',
        messages: { check: data },
        missingWarn: false,
        fallbackWarn: false
    });

    const warnings = [];
    const prevWarn = console.warn;
    console.warn = (...args) => {
        warnings.push(args.map(String).join(' '));
    };

    for (const key of Object.keys(data)) {
        const value = data[key];
        if (typeof value !== 'string') continue;
        warnings.length = 0;
        try {
            i18n.global.t(key);
        } catch (e) {
            errors.push(`${file} → ${key}: ${e.message}`);
            continue;
        }
        for (const w of warnings) {
            if (w.includes('Message compilation error')) {
                errors.push(`${file} → ${key}: ${w}`);
            }
        }
        // Bare @ in values breaks vue-i18n even when compile appears to succeed in some cases.
        if (/(^|[^'{])@/.test(value)) {
            errors.push(
                `${file} → ${key}: contains "@" (use "at-sign" in text, or "{'@'}" for a literal)`
            );
        }
    }

    console.warn = prevWarn;
}

if (errors.length) {
    console.error('vue-i18n locale validation failed:\n');
    for (const e of errors) {
        console.error('  -', e);
    }
    process.exit(1);
}

console.log(`vue-i18n: validated ${files.length} locale file(s)`);
