<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import MenuForm, { type MenuFormData } from '@/components/menus/MenuForm.vue';
import Button from '@/components/ui/Button.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t, locale } = useI18n();

const props = defineProps<{ menu: Menu; parents: Menu[] }>();

const form = useForm<MenuFormData>({
    parent_id: props.menu.parent_id,
    key: props.menu.key,
    title: props.menu.title,
    title_translations: { ...props.menu.title_translations },
    icon: props.menu.icon ?? '',
    path: props.menu.path ?? '',
    sort_order: props.menu.sort_order,
    is_active: props.menu.is_active,
    create_view_permission: false,
});
</script>

<template>
    <AppLayout :title="t('Edit :name', { name: menu.title_translations[locale] || menu.title })">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin(`/menus/${menu.id}`))">
            <MenuForm :form="form" :parents="parents" editing />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/menus')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
