<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import ItemForm, { type ItemFormData } from '@/components/public-menu/ItemForm.vue';
import Button from '@/components/ui/Button.vue';
import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';
import type { PublicMenuItem } from '@/types';

defineProps<{ parents: PublicMenuItem[] }>();

const { t } = useI18n();

const form = useForm<ItemFormData>({
    parent_id: null,
    label: '',
    label_translations: {},
    url: '',
    sort_order: 0,
    is_active: true,
});
</script>

<template>
    <AppLayout :title="t('New menu item')">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/public-menu'))">
            <ItemForm :form="form" :parents="parents" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/public-menu')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Add item') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
