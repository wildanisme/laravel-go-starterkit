// applyBrand swaps the theme's accent for the site's brand colour. The text
// on it turns dark or light by the colour's own lightness, so a pale brand
// stays readable.
export function applyBrand(color: unknown) {
    const root = document.documentElement.style;
    const names = ['--color-accent', '--color-accent-ink', '--color-accent-soft', '--color-focus'];
    if (typeof color !== 'string' || !/^#[0-9a-f]{6}$/i.test(color)) {
        names.forEach((name) => root.removeProperty(name));
        return;
    }

    const [r, g, b] = [1, 3, 5].map((i) => parseInt(color.slice(i, i + 2), 16) / 255);
    const linear = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
    const luminance = 0.2126 * linear(r) + 0.7152 * linear(g) + 0.0722 * linear(b);

    root.setProperty('--color-accent', color);
    root.setProperty('--color-focus', color);
    root.setProperty('--color-accent-ink', luminance > 0.4 ? 'oklch(18% 0.02 75)' : 'oklch(99% 0.01 85)');
    root.setProperty('--color-accent-soft', `color-mix(in oklch, ${color} 16%, var(--color-paper))`);
}
