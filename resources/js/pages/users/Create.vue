<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import Button from '@/components/ui/Button.vue';
import UserForm, { type UserFormData } from '@/components/users/UserForm.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Role } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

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
    <AppLayout :title="t('New user')">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/users'))">
            <UserForm :form="form" :roles="roles" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/users')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Create user') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
