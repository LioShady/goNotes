const BASE_URL = '/api/v1';

const TOKENS_KEY = 'auth_tokens';

export function getTokens() {
    const raw = localStorage.getItem(TOKENS_KEY);
    return raw ? JSON.parse(raw) : null;
}

export function setTokens(tokens) {
    if (tokens) localStorage.setItem(TOKENS_KEY, JSON.stringify(tokens));
    else localStorage.removeItem(TOKENS_KEY);
}

export function isAuthenticated() {
    const t = getTokens();
    return !!t?.access_token;
}

let refreshPromise = null;

async function refreshTokens() {
    const tokens = getTokens();
    if (!tokens?.refresh_token) throw new Error('No refresh token');
    if (!refreshPromise) {
        refreshPromise = fetch(`${BASE_URL}/refresh`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: tokens.refresh_token }),
        })
            .then(async (res) => {
                if (!res.ok) throw new Error('Refresh failed');
                const data = await res.json();
                setTokens(data);
                return data;
            })
            .finally(() => {
                refreshPromise = null;
            });
    }
    return refreshPromise;
}

async function request(path, { method = 'GET', body, auth = true, retry = true } = {}) {
    const headers = { 'Content-Type': 'application/json' };
    if (auth) {
        const tokens = getTokens();
        if (tokens?.access_token) headers.Authorization = `Bearer ${tokens.access_token}`;
    }

    const res = await fetch(`${BASE_URL}${path}`, {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
    });

    if (res.status === 401 && auth && retry) {
        try {
            await refreshTokens();
        } catch {
            setTokens(null);
            window.location.href = '/';
            throw new Error('Unauthorized');
        }
        return request(path, { method, body, auth, retry: false });
    }

    if (res.status === 204) return null;

    const text = await res.text();
    const data = text ? JSON.parse(text) : null;

    if (!res.ok) {
        const message = data?.error || data?.message || `Ошибка ${res.status}`;
        const err = new Error(message);
        err.status = res.status;
        throw err;
    }
    return data;
}

// Auth
export const api = {
    register: (body) => request('/register', { method: 'POST', body, auth: false }),
    login: (body) => request('/login', { method: 'POST', body, auth: false }),
    logout: (refresh_token) => request('/logout', { method: 'POST', body: { refresh_token } }),

    // Notes
    listNotes: ({ tag, limit, offset } = {}) => {
        const q = new URLSearchParams();
        if (tag) q.set('tag', tag);
        if (limit) q.set('limit', limit);
        if (offset != null) q.set('offset', offset);
        const qs = q.toString();
        return request(`/notes${qs ? `?${qs}` : ''}`);
    },
    getNote: (id) => request(`/notes/${id}`),
    createNote: (body) => request('/notes', { method: 'POST', body }),
    updateNote: (id, body) => request(`/notes/${id}`, { method: 'PUT', body }),
    deleteNote: (id) => request(`/notes/${id}`, { method: 'DELETE' }),

    // Tags
    setNoteTags: (id, tags) =>
        request(`/notes/${id}/tags`, { method: 'PUT', body: { tags } }),
    listTags: () => request('/tags'),
};