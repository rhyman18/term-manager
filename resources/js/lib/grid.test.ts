import { describe, expect, it } from 'vitest';
import { neighbor, wallGrid } from './grid';

describe('wallGrid', () => {
    it.each([
        [1, 2, 829],
        [4, 2, 762],
        [5, 3, 551],
        [9, 3, 486],
        [10, 4, 412],
        [16, 4, 348],
        [17, 5, 328],
        [25, 5, 265],
        [26, 6, 265],
        [31, 6, 240],
    ])('fits %i tiles on a 1920px screen', (tiles, cols, tile) => {
        expect(wallGrid(tiles, 1664, 857, 1.92)).toEqual({ cols, tile });
    });

    it('fits a 2560px screen and a laptop', () => {
        expect(wallGrid(26, 2304, 1217, 1.92)).toEqual({ cols: 6, tile: 379 });
        expect(wallGrid(21, 1256, 747, 1.92)).toEqual({ cols: 5, tile: 240 });
    });

    it('adds a column only when a short window would scroll', () => {
        expect(wallGrid(13, 1664, 583, 1.92)).toEqual({ cols: 5, tile: 311 });
    });

    it('sizes rows for the tiles drawn when the new-session tile is hidden', () => {
        expect(wallGrid(3, 1664, 752, 1.92, 2)).toEqual({ cols: 2, tile: 829 });
        expect(wallGrid(1, 1664, 752, 1.92, 0)).toEqual({ cols: 2, tile: 829 });
    });

    it('keeps every row on screen until the tiles reach the floor', () => {
        for (let tiles = 1; tiles <= 40; tiles++) {
            const { cols, tile } = wallGrid(tiles, 1664, 857, 1.92);
            const rows = Math.ceil(tiles / cols);
            expect(cols * tile + (cols - 1) * 5).toBeLessThanOrEqual(1664);
            if (tile > 240) expect(rows * (tile / 1.92 + 29) + (rows - 1) * 5).toBeLessThanOrEqual(857);
        }
    });
});

describe('neighbor', () => {
    it.each([
        [0, 'ArrowRight', 1],
        [2, 'ArrowRight', 3],
        [7, 'ArrowRight', 0],
        [0, 'ArrowLeft', 7],
        [1, 'ArrowDown', 4],
        [4, 'ArrowDown', 7],
        [5, 'ArrowDown', 7],
        [6, 'ArrowDown', 6],
        [7, 'ArrowDown', 7],
        [1, 'ArrowUp', 1],
        [4, 'ArrowUp', 1],
        [3, 'Enter', 3],
    ])('moves from cell %i with %s to %i on 8 cells in 3 columns', (i, key, to) => {
        expect(neighbor(i, 8, 3, key)).toBe(to);
    });

    it('stays put on one cell and finds nothing on none', () => {
        expect(neighbor(0, 1, 2, 'ArrowDown')).toBe(0);
        expect(neighbor(0, 1, 2, 'ArrowRight')).toBe(0);
        expect(neighbor(0, 0, 2, 'ArrowRight')).toBe(-1);
    });
});
