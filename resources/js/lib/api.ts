export class ApiError extends Error {
    constructor(
        public status: number,
        public errors: Record<string, string[]>,
        message: string,
    ) {
        super(message);
    }

    first(field: string): string {
        return this.errors[field]?.[0] ?? '';
    }
}

export async function api<T = void>(method: string, url: string, body?: unknown): Promise<T> {
    const res = await fetch(url, {
        method,
        credentials: 'same-origin',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (res.status === 401) {
        location.reload();
    }
    if (res.status === 204) {
        return undefined as T;
    }

    const data = (await res.json().catch(() => ({}))) as { message?: string; errors?: Record<string, string[]> };
    if (!res.ok) {
        console.warn('api: request failed', method, url, res.status);
        throw new ApiError(res.status, data.errors ?? {}, data.message ?? `Permintaan gagal (${res.status}).`);
    }

    return data as T;
}

export function errorText(err: unknown): string {
    if (err instanceof ApiError) {
        return Object.values(err.errors)[0]?.[0] ?? err.message;
    }

    return 'Server tidak bisa dihubungi.';
}
