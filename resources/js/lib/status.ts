import { blank, wall, type Flag, type Runtime } from '../composables/useWall';
import type { Session } from '../types';

export const colors = { fail: '#df6c5a', warn: '#e5c872', done: '#79be7e', unread: '#67b5ed' };

const flagColors: Record<Flag, string> = {
    fail: colors.fail,
    alert: colors.warn,
    done: colors.done,
    unread: colors.unread,
};

export interface Status {
    kind: 'stopped' | 'exited' | 'password' | 'connecting' | 'run' | 'idle' | Flag;
    text: string;
    color: string | null;
}

export function status(s: Session, r: Runtime): Status {
    if (s.stopped) return { kind: 'stopped', text: 'berhenti', color: null };
    if (!r.alive) {
        return r.code === 0
            ? { kind: 'exited', text: 'selesai · exit 0', color: null }
            : { kind: 'fail', text: `gagal · exit ${r.code ?? '?'}`, color: colors.fail };
    }
    if (r.password) return { kind: 'password', text: 'menunggu password', color: colors.warn };
    if (r.flag) return { kind: r.flag.kind, text: r.flag.text, color: flagColors[r.flag.kind] };
    if (!r.connected) return { kind: 'connecting', text: 'menghubungkan…', color: null };

    return r.phase === 'idle'
        ? { kind: 'idle', text: 'siaga', color: null }
        : { kind: 'run', text: 'berjalan', color: null };
}

export function worst(list: Status[]): string | null {
    if (list.some((s) => s.kind === 'fail')) return colors.fail;
    if (list.some((s) => s.kind === 'password' || s.kind === 'alert')) return colors.warn;

    return null;
}

export function statusOf(s: Session): Status {
    return status(s, wall.runtime[s.id] ?? blank(s.alive));
}

export interface Marks {
    phase: Runtime['phase'];
    sawCommand: boolean;
    commandAt: number;
    promptAt: number;
}

export type Mark = { kind: Flag; text: string } | 'command' | null;

// NOTE: OSC 133 comes from the shell integration in terminals/shell; A = prompt, C = command start, D;<exit> = command end.
export function shellMark(m: Marks, data: string, now: number, live: boolean): Mark {
    switch (data[0]) {
        case 'A':
            m.phase = 'idle';
            m.promptAt = now;
            return null;
        case 'C':
            m.phase = 'running';
            m.sawCommand = true;
            m.commandAt = live ? now : 0;
            return 'command';
        case 'D': {
            if (!m.sawCommand) return null;
            const code = Number.parseInt(data.slice(2), 10) || 0;
            const took = m.commandAt ? now - m.commandAt : 0;
            m.sawCommand = false;
            m.commandAt = 0;
            if (code !== 0) return { kind: 'fail', text: `gagal · exit ${code}` };
            return took > 10_000 ? { kind: 'done', text: 'selesai' } : null;
        }
    }

    return null;
}
