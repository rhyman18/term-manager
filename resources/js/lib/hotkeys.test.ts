import { afterEach, describe, expect, it, vi } from 'vitest';

type Keys = Partial<Pick<KeyboardEvent, 'key' | 'code' | 'metaKey' | 'ctrlKey' | 'shiftKey' | 'altKey'>>;

async function load(platform: string) {
    vi.resetModules();
    vi.stubGlobal('navigator', { platform });
    const mod = await import('./hotkeys');
    return { ...mod, press: (k: Keys) => mod.hotkey({ type: 'keydown', key: '', code: '', ...k } as KeyboardEvent) };
}

afterEach(() => vi.unstubAllGlobals());

describe('hotkeys on Linux and Windows', () => {
    it('uses Ctrl+Shift chords', async () => {
        const { press, keys, isMac } = await load('Linux x86_64');
        expect(isMac).toBe(false);
        expect(press({ code: 'KeyK', key: 'K', ctrlKey: true, shiftKey: true })).toEqual({ action: 'palette' });
        expect(press({ code: 'Digit2', key: '@', ctrlKey: true, shiftKey: true })).toEqual({ action: 'focus', n: 2 });
        expect(press({ code: 'KeyX', key: 'X', ctrlKey: true, shiftKey: true })).toEqual({ action: 'close' });
        expect(press({ key: 'Enter', ctrlKey: true, shiftKey: true })).toEqual({ action: 'maximize' });
        expect(press({ key: 'F11' })).toEqual({ action: 'fullscreen' });
        expect(press({ key: 'ArrowRight', ctrlKey: true, shiftKey: true })).toEqual({ action: 'tab', step: 1 });
        expect(keys.palette).toBe('Ctrl+Shift+K');
        expect(keys.tileAria).toContain('Control+Shift+Enter');
    });

    it('never claims terminal keys', async () => {
        const { press } = await load('Win32');
        for (const code of ['KeyW', 'KeyT', 'KeyN', 'KeyC', 'KeyV', 'KeyK', 'KeyX', 'KeyB']) {
            expect(press({ code, key: code.slice(3).toLowerCase(), ctrlKey: true })).toBeNull();
            expect(press({ code, key: code.slice(3).toLowerCase(), altKey: true })).toBeNull();
        }
        for (const code of ['KeyC', 'KeyV', 'KeyW', 'KeyT', 'KeyN']) {
            expect(press({ code, key: code.slice(3), ctrlKey: true, shiftKey: true })).toBeNull();
        }
        expect(press({ key: 'Escape' })).toBeNull();
        expect(press({ code: 'Digit1', key: '1', altKey: true })).toBeNull();
    });
});

describe('escLeaves', () => {
    it('leaves at once at an idle prompt and on a quick second Esc in a program', async () => {
        const { escLeaves } = await load('MacIntel');
        expect(escLeaves(true, Infinity)).toBe(true);
        expect(escLeaves(false, Infinity)).toBe(false);
        expect(escLeaves(false, 250)).toBe(true);
        expect(escLeaves(false, 400)).toBe(false);
    });
});

describe('hotkeys on macOS', () => {
    it('uses Command chords', async () => {
        const { press, keys, isMac } = await load('MacIntel');
        expect(isMac).toBe(true);
        expect(press({ code: 'KeyK', key: 'k', metaKey: true })).toEqual({ action: 'palette' });
        expect(press({ code: 'KeyX', key: 'x', metaKey: true })).toEqual({ action: 'close' });
        expect(press({ code: 'KeyX', key: 'x', metaKey: true, shiftKey: true })).toBeNull();
        expect(press({ key: 'Escape', metaKey: true })).toBeNull();
        expect(press({ key: 'Enter', metaKey: true })).toEqual({ action: 'maximize' });
        expect(press({ key: 'Enter', metaKey: true, shiftKey: true })).toEqual({ action: 'fullscreen' });
        expect(press({ code: 'KeyB', key: 'b', metaKey: true, shiftKey: true })).toEqual({ action: 'broadcast' });
        expect(press({ code: 'KeyK', key: 'k', ctrlKey: true })).toBeNull();
        expect(press({ key: 'F11' })).toBeNull();
        expect(keys.palette).toBe('⌘K');
    });
});
