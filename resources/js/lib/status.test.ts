import { describe, expect, it } from 'vitest';
import { shellMark, type Marks } from './status';

function run(seq: [string, number][], live = true) {
    const m: Marks = { phase: 'unknown', sawCommand: false, commandAt: 0, promptAt: 0 };
    const marks = seq.map(([data, at]) => shellMark(m, data, at, live));
    return { m, marks };
}

describe('shellMark', () => {
    it('ignores a command end without a command start', () => {
        const { m, marks } = run([
            ['A', 0],
            ['D', 10],
            ['A', 20],
        ]);
        expect(marks).toEqual([null, null, null]);
        expect(m.phase).toBe('idle');
    });

    it('flags a failed command', () => {
        const { marks } = run([
            ['A', 0],
            ['C', 10],
            ['D;1', 20],
            ['A', 30],
        ]);
        expect(marks[2]).toEqual({ kind: 'fail', text: 'gagal · exit 1' });
    });

    it('counts repeated marks once and flags long commands as done', () => {
        const { m, marks } = run([
            ['A', 0],
            ['A', 5],
            ['C', 10],
            ['C', 20],
            ['D;0', 12_000],
        ]);
        expect(marks[4]).toEqual({ kind: 'done', text: 'selesai' });
        expect(m.phase).toBe('running');
    });

    it('keeps short successful commands quiet and accepts click_events params', () => {
        const { marks } = run([
            ['A;click_events=1', 0],
            ['C', 10],
            ['D;0', 500],
        ]);
        expect(marks).toEqual([null, 'command', null]);
    });

    it('never reports a duration for commands seen during replay', () => {
        const { marks } = run(
            [
                ['C', 10],
                ['D;0', 60_000],
            ],
            false,
        );
        expect(marks[1]).toBeNull();
    });
});
