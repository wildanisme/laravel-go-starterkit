const formatters = new Map<string, Intl.DateTimeFormat>();

// Dates follow the application's language, not the browser's, so a page
// in Indonesian never mixes in an English month name.
export function formatDateTime(value: string, locale: string): string {
    let formatter = formatters.get(locale);
    if (!formatter) {
        formatter = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
        formatters.set(locale, formatter);
    }

    return formatter.format(new Date(value));
}

export function eventTone(event: string): 'neutral' | 'success' | 'info' | 'danger' {
    if (['created', 'restored', 'login'].includes(event)) return 'success';
    if (['deleted', 'trashed', 'login-failed'].includes(event)) return 'danger';
    if (event.endsWith('-synced') || event === 'updated') return 'info';

    return 'neutral';
}
