import { wall, type Runtime } from '../composables/useWall';
import type { Session } from '../types';

export const colors = { fail: '#df6c5a', warn: '#e5c872', done: '#79be7e', unread: '#67b5ed' };

export interface Status {
    kind: 'stopped' | 'fail' | 'exited' | 'password' | 'connecting' | 'run';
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
    if (!r.connected) return { kind: 'connecting', text: 'menghubungkan…', color: null };

    return { kind: 'run', text: 'berjalan', color: null };
}

export function worst(list: Status[]): string | null {
    if (list.some((s) => s.kind === 'fail')) return colors.fail;
    if (list.some((s) => s.kind === 'password')) return colors.warn;

    return null;
}

export function statusOf(s: Session): Status {
    return status(s, wall.runtime[s.id] ?? { connected: false, alive: s.alive, code: null, password: false });
}
