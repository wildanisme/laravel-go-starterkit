<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import UserForm, { type UserFormData } from '@/components/users/UserForm.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Role } from '@/types';

defineProps<{ roles: Role[] }>();

const form = useForm<UserFormData>({
    name: '',
    email: '',
    password: '',
    password_confirmation: '',
    is_active: true,
    role_ids: [],
});
</script>

<template>
    <AppLayout title="New user">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/users'))">
            <UserForm :form="form" :roles="roles" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/users')">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Create user</Button>
            </div>
        </form>
    </AppLayout>
</template>
