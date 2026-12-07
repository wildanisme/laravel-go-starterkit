<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import RoleForm, { type RoleFormData } from '@/components/roles/RoleForm.vue';
import Button from '@/components/ui/Button.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu, Role } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{ role: Role; permissionIds: number[]; menus: Menu[] }>();

const form = useForm<RoleFormData>({
    name: props.role.name,
    label: props.role.label,
    permission_ids: [...props.permissionIds],
});
</script>

<template>
    <AppLayout :title="t('Edit :name', { name: role.label })">
        <form class="grid max-w-5xl gap-6" @submit.prevent="form.put(admin(`/roles/${role.id}`))">
            <RoleForm :form="form" :menus="menus" :name-locked="role.name === 'user'" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/roles')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
