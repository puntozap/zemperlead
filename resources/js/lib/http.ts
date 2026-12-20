/** The CSRF token Laravel keeps in a cookie, which `fetch` doesn't send back by itself. */
function csrfToken(): string {
    const cookie = document.cookie.split('; ').find((entry) => entry.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

export interface Reply<T> {
    ok: boolean;
    status: number;
    data: (T & { error?: string }) | null;
}

/** A JSON request to the app that doesn't change the page, for the pieces of a screen that talk on their own. */
export async function send<T>(method: 'GET' | 'POST' | 'DELETE', url: string, body?: unknown): Promise<Reply<T>> {
    const init: RequestInit = {
        method,
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'X-Requested-With': 'XMLHttpRequest',
            'X-XSRF-TOKEN': csrfToken(),
            ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
        },
    };
    if (body !== undefined) init.body = JSON.stringify(body);

    const response = await fetch(url, init);

    const data = (await response.json().catch(() => null)) as Reply<T>['data'];

    return { ok: response.ok, status: response.status, data };
}
