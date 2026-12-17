import type { ITheme } from '@xterm/xterm';
import { isMac } from './hotkeys';

export const theme: ITheme = {
    background: '#191d27',
    foreground: '#e0e0e0',
    cursor: '#e0e0e0',
    cursorAccent: '#191d27',
    selectionBackground: '#273d4c',
    black: '#35424c',
    red: '#b45648',
    green: '#6caa71',
    yellow: '#c4ac62',
    blue: '#6d96b4',
    magenta: '#bd7bcd',
    cyan: '#7ccbcd',
    white: '#dee5eb',
    brightBlack: '#465c6d',
    brightRed: '#df6c5a',
    brightGreen: '#79be7e',
    brightYellow: '#e5c872',
    brightBlue: '#67b5ed',
    brightMagenta: '#d389e5',
    brightCyan: '#84dde0',
    brightWhite: '#e5eff5',
};

export const fontFamily =
    '"SF Mono Terminal", "SF Mono", Menlo, "JetBrains Mono", "Cascadia Mono", "Ubuntu Sans Mono", "Ubuntu Mono", "Adwaita Mono", "DejaVu Sans Mono", "Noto Sans Mono", "Liberation Mono", Consolas, "Symbols Nerd Font Mono", monospace';

export const fontSize = isMac ? 12 : 13;

export const defaultSize = { cols: 120, rows: 30 };

let fonts: Promise<void> | null = null;

export function fontsReady(sfMono: boolean): Promise<void> {
    fonts ??= (async () => {
        if (!sfMono) {
            return;
        }
        try {
            const face = new FontFace('SF Mono Terminal', 'url(/fonts/sf-mono-terminal.ttf)', { weight: '100 900' });
            document.fonts.add(await face.load());
        } catch (err) {
            console.warn('theme: SF Mono could not load, using fallback fonts', err);
        }
    })();

    return fonts;
}
