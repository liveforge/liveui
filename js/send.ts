/** Errors by field, with `form` for one about the whole request. */
export type SendErrors = Record<string, string>;

/**
 * The data as a multipart form, lists and rows in brackets
 * (`schemes[0][scheme_id]`) as the server's binding reads them.
 */
function formData(data: Record<string, unknown>): FormData {
    const out = new FormData();
    const add = (key: string, value: unknown) => {
        if (value == null) return;
        if (value instanceof File) out.append(key, value);
        else if (Array.isArray(value)) value.forEach((item, i) => add(`${key}[${i}]`, item));
        else if (typeof value === 'object')
            for (const [k, v] of Object.entries(value as Record<string, unknown>)) add(`${key}[${k}]`, v);
        else out.append(key, String(value as string | number | boolean));
    };
    for (const [k, v] of Object.entries(data)) add(k, v);
    return out;
}

const hasFile = (value: unknown): boolean =>
    value instanceof File ||
    (Array.isArray(value) && value.some(hasFile)) ||
    (value != null && typeof value === 'object' && Object.values(value).some(hasFile));

/**
 * Sends a live page's form, as JSON or, when it carries a file, as a
 * multipart form, and reads validation errors from a 422 reply. Undefined
 * means it was done.
 */
export async function send(
    method: 'post' | 'put' | 'patch' | 'delete',
    action: string,
    data?: Record<string, unknown>,
): Promise<SendErrors | undefined> {
    try {
        const xsrf = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]*)/);
        const multipart = method !== 'delete' && hasFile(data);
        const response = await fetch(action, {
            method: method.toUpperCase(),
            headers: {
                Accept: 'application/json',
                // The browser sets a multipart body's type, with its boundary.
                ...(multipart ? {} : { 'Content-Type': 'application/json' }),
                'X-Requested-With': 'XMLHttpRequest',
                Prefer: 'return=minimal',
                ...(xsrf ? { 'X-XSRF-TOKEN': decodeURIComponent(xsrf[1]) } : {}),
            },
            credentials: 'same-origin',
            // The handlers answer with a redirect back; following it would
            // repeat a PUT or DELETE on the page's URL (405).
            redirect: 'manual',
            body: method === 'delete' ? undefined : multipart ? formData(data ?? {}) : JSON.stringify(data ?? {}),
        });
        if (response.ok || response.type === 'opaqueredirect') return undefined;
        if (import.meta.env.DEV)
            console.error('send:', method.toUpperCase(), action, response.status, await response.clone().text());
        if (response.status === 422) {
            const body = (await response.json().catch(() => ({}))) as {
                message?: string;
                errors?: Record<string, string | string[]>;
            };
            const errors = Object.fromEntries(
                Object.entries(body.errors ?? {}).map(([k, v]) => [k, Array.isArray(v) ? v[0] : v]),
            );
            return Object.keys(errors).length ? errors : { form: body.message ?? 'The form has errors.' };
        }
        if (response.status === 403) return { form: 'You may not do that.' };
        if (response.status === 413) return { form: 'The file is too large to send.' };
        return { form: `Something went wrong (${response.status}). Try again.` };
    } catch (e) {
        if (import.meta.env.DEV) console.error('send:', method.toUpperCase(), action, e);
        return { form: 'Could not reach the server. Try again.' };
    }
}

/** The first of the errors, to show on its own. */
export const firstError = (errors: SendErrors) => errors.form ?? Object.values(errors)[0];
