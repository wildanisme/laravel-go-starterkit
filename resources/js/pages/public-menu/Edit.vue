<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import ItemForm, { type ItemFormData } from '@/components/public-menu/ItemForm.vue';
import Button from '@/components/ui/Button.vue';
import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';
import type { PublicMenuItem } from '@/types';

const props = defineProps<{ item: PublicMenuItem; parents: PublicMenuItem[] }>();

const { t } = useI18n();

const form = useForm<ItemFormData>({
    parent_id: props.item.parent_id,
    label: props.item.label,
    label_translations: { ...props.item.label_translations },
    url: props.item.url,
    sort_order: props.item.sort_order,
    is_active: props.item.is_active,
});
</script>

<template>
    <AppLayout :title="t('Edit :name', { name: item.label })">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin(`/public-menu/${item.id}`))">
            <ItemForm :form="form" :parents="parents" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/public-menu')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
