const GAP = 5;
// NOTE: .umd is 28px and the dashed "Sesi baru" tile is about 1px taller, so a row needs 29px below the screen.
const STRIP = 29;
const MIN = 240;

// NOTE: columns follow the tile count (2 up to 4 tiles, 3 up to 9, 4 up to 16, …) so a window resize does not
// reflow the wall; tiles then shrink until every row fits the visible height. Only a window too short for that at
// MIN adds columns, and past the widest grid at MIN the wall scrolls. drawn < tiles when the "Sesi baru" tile is hidden.
export function wallGrid(
    tiles: number,
    width: number,
    height: number,
    ratio: number,
    drawn = tiles,
): { cols: number; tile: number } {
    const most = Math.max(2, Math.floor((width + GAP) / (MIN + GAP)));
    const fit = (cols: number): number => {
        const rows = Math.ceil(drawn / cols);
        return ((height - (rows - 1) * GAP) / rows - STRIP) * ratio;
    };
    let cols = Math.max(2, Math.min(Math.ceil(Math.sqrt(tiles)), most));
    while (cols < most && fit(cols) < MIN) cols++;
    const fill = (width - (cols - 1) * GAP) / cols;
    return { cols, tile: Math.floor(Math.min(fill, Math.max(fit(cols), MIN))) };
}

export function neighbor(i: number, n: number, cols: number, key: string): number {
    if (!n) return -1;
    switch (key) {
        case 'ArrowRight':
            return (i + 1) % n;
        case 'ArrowLeft':
            return (i - 1 + n) % n;
        case 'ArrowDown':
            return Math.floor(i / cols) < Math.floor((n - 1) / cols) ? Math.min(i + cols, n - 1) : i;
        case 'ArrowUp':
            return i >= cols ? i - cols : i;
    }
    return i;
}
