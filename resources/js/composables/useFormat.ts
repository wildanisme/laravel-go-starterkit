const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

export function formatDateTime(value: string): string {
    return dateTime.format(new Date(value));
}

export function eventTone(event: string): 'neutral' | 'success' | 'info' | 'danger' {
    if (['created', 'restored', 'login'].includes(event)) return 'success';
    if (['deleted', 'trashed', 'login-failed'].includes(event)) return 'danger';
    if (event.endsWith('-synced') || event === 'updated') return 'info';

    return 'neutral';
}
