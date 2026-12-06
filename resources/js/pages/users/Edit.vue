<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import UserForm, { type UserFormData } from '@/components/users/UserForm.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Role, UserWithRoles } from '@/types';

const props = defineProps<{ user: UserWithRoles; roles: Role[] }>();

const form = useForm<UserFormData>({
    name: props.user.name,
    email: props.user.email,
    password: '',
    password_confirmation: '',
    is_active: props.user.is_active,
    role_ids: (props.user.roles ?? []).map((role) => role.id),
});
</script>

<template>
    <AppLayout :title="`Edit ${user.name}`">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin(`/users/${user.id}`))">
            <UserForm :form="form" :roles="roles" editing />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/users')">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Save changes</Button>
            </div>
        </form>
    </AppLayout>
</template>
