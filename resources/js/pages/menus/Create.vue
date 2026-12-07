<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import MenuForm, { type MenuFormData } from '@/components/menus/MenuForm.vue';
import Button from '@/components/ui/Button.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

defineProps<{ parents: Menu[] }>();

const form = useForm<MenuFormData>({
    parent_id: null,
    key: '',
    title: '',
    title_translations: {},
    icon: '',
    path: '',
    sort_order: 0,
    is_active: true,
    create_view_permission: true,
});
</script>

<template>
    <AppLayout :title="t('New menu')">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/menus'))">
            <MenuForm :form="form" :parents="parents" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/menus')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Create menu') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
