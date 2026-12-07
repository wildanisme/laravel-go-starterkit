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

// formatBytes writes a file size the way people read it, in the
// application's language: 840 KB, 2.4 MB.
export function formatBytes(bytes: number, locale: string): string {
    const units = ['byte', 'kilobyte', 'megabyte', 'gigabyte'];
    let value = bytes;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
        value /= 1024;
        unit++;
    }

    return new Intl.NumberFormat(locale, {
        style: 'unit',
        unit: units[unit],
        unitDisplay: 'short',
        maximumFractionDigits: unit === 0 ? 0 : 1,
    }).format(value);
}
