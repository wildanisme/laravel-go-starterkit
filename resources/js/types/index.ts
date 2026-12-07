export interface User {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
}

export interface Site {
    name: string;
    tagline: string;
    logo: string;
    logo_dark: string;
    favicon: string;
    brand_color: string;
    theme: BrandPalette | null;
}

export interface BrandTones {
    accent: string;
    ink: string;
    soft: string;
}

export interface BrandPalette {
    light: BrandTones;
    dark: BrandTones;
}

export interface PublicLocale {
    prefix: string;
    alternates: { code: string; name: string; url: string; current: boolean }[];
}

export interface PublicProps {
    public: {
        description: string;
        contact: { email: string; phone: string; address: string };
        social: { network: string; url: string }[];
        menu: PublicLink[];
    };
}

export interface SharedProps {
    name: string;
    site: Site;
    status: string | null;
    auth: {
        user: User | null;
        roles: string[];
        permissions: string[];
        isSuperAdmin: boolean;
        impersonator: { id: number; name: string } | null;
    };
    navigation: NavItem[];
    adminPath: string;
    features: { registration: boolean };
    locale: string;
    translations: Record<string, string>;
    languages: { code: string; name: string }[];
    [key: string]: unknown;
}

export interface NavItem {
    key: string;
    title: string;
    icon: string | null;
    path: string | null;
    children: NavItem[];
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    from: number | null;
    to: number | null;
    total: number;
    links: PaginationLink[];
}

export interface Column {
    key: string;
    label: string;
    class?: string;
}

export interface Role {
    id: number;
    name: string;
    label: string;
    users_count?: number;
    permissions_count?: number;
}

export interface UserWithRoles extends User {
    roles?: Role[];
}

export interface Permission {
    id: number;
    menu_id: number;
    action: string;
    name: string;
    label: string;
    menu?: Menu;
    roles_count?: number;
}

export interface Menu {
    id: number;
    parent_id: number | null;
    key: string;
    title: string;
    title_translations: Record<string, string>;
    icon: string | null;
    path: string | null;
    sort_order: number;
    is_active: boolean;
    deleted_at: string | null;
    parent?: Menu | null;
    children?: Menu[];
    permissions?: Permission[];
}

export interface AuditLog {
    id: number;
    user_id: number | null;
    event: string;
    auditable_type: string | null;
    auditable_id: number | null;
    old_values: Record<string, unknown> | null;
    new_values: Record<string, unknown> | null;
    ip_address: string | null;
    user_agent: string | null;
    created_at: string;
    user?: User | null;
    impersonator_id: number | null;
    impersonator?: User | null;
}

export interface Option {
    value: string | number;
    label: string;
}

export interface Language {
    id: number;
    code: string;
    name: string;
    is_default: boolean;
    is_active: boolean;
    sort_order: number;
}

export interface PublicMenuItem {
    id: number;
    parent_id: number | null;
    label: string;
    label_translations: Record<string, string>;
    url: string;
    sort_order: number;
    is_active: boolean;
}

export interface PublicLink {
    label: string;
    url: string;
    external: boolean;
    children: PublicLink[];
}

export interface Media {
    id: number;
    disk: string;
    path: string;
    name: string;
    mime_type: string;
    size: number;
    width: number | null;
    height: number | null;
    alt: string;
    alt_translations: Record<string, string>;
    url: string;
    link: string;
    created_at: string;
    creator?: User | null;
}
