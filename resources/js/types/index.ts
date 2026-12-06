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

export interface SharedProps {
    name: string;
    status: string | null;
    auth: {
        user: User | null;
        roles: string[];
        permissions: string[];
        isSuperAdmin: boolean;
    };
    [key: string]: unknown;
}
