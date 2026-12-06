import { usePage } from '@inertiajs/vue3';

import type { SharedProps } from '@/types';

/**
 * Hides controls the user may not use. The server still checks every request.
 */
export function useCan() {
    const page = usePage<SharedProps>();

    return (permission: string): boolean =>
        page.props.auth.isSuperAdmin || page.props.auth.permissions.includes(permission);
}
