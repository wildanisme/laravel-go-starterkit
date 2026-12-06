<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { useForm } from '@inertiajs/vue3';

import MenuForm, { type MenuFormData } from '@/components/menus/MenuForm.vue';
import Button from '@/components/ui/Button.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';

defineProps<{ parents: Menu[] }>();

const form = useForm<MenuFormData>({
    parent_id: null,
    key: '',
    title: '',
    icon: '',
    path: '',
    sort_order: 0,
    is_active: true,
    create_view_permission: true,
});
</script>

<template>
    <AppLayout title="New menu">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/menus'))">
            <MenuForm :form="form" :parents="parents" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/menus')">Cancel</Button>
                <Button type="submit" :disabled="form.processing">Create menu</Button>
            </div>
        </form>
    </AppLayout>
</template>
