import { markRaw, onBeforeUnmount, onMounted, reactive, ref, watch, type Ref } from 'vue';
import { Terminal } from '@xterm/xterm';
import { FitAddon } from '@xterm/addon-fit';
import { Unicode11Addon } from '@xterm/addon-unicode11';
import { WebLinksAddon } from '@xterm/addon-web-links';
import '@xterm/xterm/css/xterm.css';
import { hotkey, isMac } from '../lib/hotkeys';
import { defaultSize, fontFamily, fontSize, fontsReady, theme } from '../lib/theme';
import { refreshSessions, runtime } from './useWall';
import type { Session } from '../types';

export interface Connection {
    term: Terminal;
    send(data: string): void;
}

export const connections = new Map<string, Connection>();

const encoder = new TextEncoder();

export function useTerminal(session: () => Session, host: Ref<HTMLElement | null>, sfMono: boolean) {
    const id = session().id;
    const state = runtime(id);
    const natural = reactive({ w: 0, h: 0 });
    const opened = ref(false);
    const term = markRaw(
        new Terminal({
            ...defaultSize,
            fontFamily,
            fontSize,
            theme,
            scrollback: 5000,
            allowProposedApi: true,
            cursorBlink: false,
            cursorInactiveStyle: 'outline',
            macOptionClickForcesSelection: true,
        }),
    );
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.loadAddon(new Unicode11Addon());
    term.loadAddon(new WebLinksAddon());
    term.unicode.activeVersion = '11';

    // NOTE: the server answers DA1 itself, so xterm's own reply would reach the shell twice.
    term.parser.registerCsiHandler({ final: 'c' }, () => true);
    term.attachCustomKeyEventHandler((e) => {
        if (hotkey(e)) return false;
        if (!isMac && e.ctrlKey && e.shiftKey && e.code === 'KeyC') {
            if (e.type === 'keydown' && term.hasSelection()) {
                e.preventDefault();
                void navigator.clipboard.writeText(term.getSelection());
            }
            return false;
        }
        if (!isMac && e.ctrlKey && e.shiftKey && e.code === 'KeyV') return false;
        return true;
    });

    let ws: WebSocket | null = null;
    let replaying = false;
    let snapshotNext = false;
    let failures = 0;
    let retryTimer = 0;
    let disposed = false;
    let onHello: (cols: number, rows: number) => void = () => {};

    function send(data: string | Uint8Array<ArrayBuffer>): void {
        if (ws?.readyState === WebSocket.OPEN && !replaying) {
            ws.send(typeof data === 'string' ? encoder.encode(data) : data);
        }
    }

    function resizeTo(cols: number, rows: number): void {
        if (cols !== term.cols || rows !== term.rows) term.resize(cols, rows);
        if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ t: 'resize', cols, rows }));
    }

    function control(msg: { t: string; [k: string]: unknown }): void {
        switch (msg.t) {
            case 'hello':
                state.alive = msg.alive as boolean;
                state.code = (msg.code as number | undefined) ?? null;
                state.password = msg.echo === false;
                replaying = true;
                snapshotNext = true;
                term.reset();
                term.resize(msg.cols as number, msg.rows as number);
                break;
            case 'size':
                if (msg.cols !== term.cols || msg.rows !== term.rows)
                    term.resize(msg.cols as number, msg.rows as number);
                break;
            case 'exit':
                state.alive = false;
                state.code = msg.code as number;
                state.password = false;
                break;
            case 'echo':
                state.password = msg.on === false;
                break;
        }
    }

    function connect(): void {
        clearTimeout(retryTimer);
        ws?.close(1000);
        if (disposed || session().stopped) return;

        const socket = new WebSocket(
            `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/sessions/${id}`,
        );
        socket.binaryType = 'arraybuffer';
        ws = socket;
        socket.onopen = () => {
            failures = 0;
            state.connected = true;
        };
        socket.onmessage = (ev) => {
            if (typeof ev.data === 'string') {
                control(JSON.parse(ev.data) as { t: string });
                return;
            }
            const data = new Uint8Array(ev.data as ArrayBuffer);
            if (!snapshotNext) {
                term.write(data);
                return;
            }
            snapshotNext = false;
            term.write(data, () => {
                replaying = false;
                onHello(term.cols, term.rows);
            });
        };
        socket.onclose = (ev) => {
            if (ws !== socket) return;
            state.connected = false;
            ws = null;
            if (disposed || ev.code === 1000) return;
            failures++;
            if (failures >= 3) refreshSessions();
            retryTimer = window.setTimeout(connect, Math.min(500 * 2 ** failures, 10_000));
        };
    }

    term.onData((d) => send(d));
    term.onBinary((d) => send(Uint8Array.from(d, (c) => c.charCodeAt(0))));
    term.onRender(measure);
    term.onResize(measure);

    function measure(): void {
        const screen = term.element?.querySelector<HTMLElement>('.xterm-screen');
        const w = parseFloat(screen?.style.width ?? '');
        const h = parseFloat(screen?.style.height ?? '');
        if (w > 0 && h > 0 && (w !== natural.w || h !== natural.h)) {
            natural.w = w;
            natural.h = h;
        }
    }

    watch([() => session().stopped, () => session().started_at], () => connect());

    onMounted(async () => {
        await fontsReady(sfMono);
        if (disposed || !host.value) return;
        term.open(host.value);
        measure();
        opened.value = true;
        connections.set(id, { term, send });
        connect();
    });

    onBeforeUnmount(() => {
        disposed = true;
        clearTimeout(retryTimer);
        ws?.close(1000);
        connections.delete(id);
        term.dispose();
    });

    return {
        term,
        fit,
        natural,
        opened,
        state,
        resizeTo,
        reconnect: connect,
        onHello: (fn: typeof onHello) => (onHello = fn),
    };
}
