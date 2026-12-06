<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { router } from '@inertiajs/vue3';
import { Eye } from 'lucide-vue-next';
import { reactive, watch } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import DataTable from '@/components/ui/DataTable.vue';
import Input from '@/components/ui/Input.vue';
import Pagination from '@/components/ui/Pagination.vue';
import Select from '@/components/ui/Select.vue';
import { eventTone, formatDateTime } from '@/composables/useFormat';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AuditLog, Column, Option, Paginated } from '@/types';

const props = defineProps<{
    logs: Paginated<AuditLog>;
    filters: { user: number; type: string; event: string; from: string; to: string };
    options: { users: Option[]; types: Option[]; events: Option[] };
}>();

const filters = reactive({
    user: props.filters.user || '',
    type: props.filters.type,
    event: props.filters.event,
    from: props.filters.from,
    to: props.filters.to,
});

watch(filters, () => {
    const query = Object.fromEntries(Object.entries(filters).filter(([, value]) => value !== ''));
    router.get(admin('/audit-logs'), query, { preserveState: true, preserveScroll: true, replace: true });
});

function reset() {
    Object.assign(filters, { user: '', type: '', event: '', from: '', to: '' });
}

const columns: Column[] = [
    { key: 'created_at', label: 'When' },
    { key: 'user', label: 'User' },
    { key: 'event', label: 'Event' },
    { key: 'subject', label: 'Subject' },
    { key: 'ip_address', label: 'IP' },
    { key: 'actions', label: '', class: 'text-right' },
];
</script>

<template>
    <AppLayout title="Audit logs">
        <div class="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-6">
            <Select v-model="filters.user" aria-label="Filter by user" class="lg:col-span-2">
                <option value="">Any user</option>
                <option v-for="option in options.users" :key="option.value" :value="option.value">
                    {{ option.label }}
                </option>
            </Select>
            <Select v-model="filters.type" aria-label="Filter by subject type">
                <option value="">Any subject</option>
                <option v-for="option in options.types" :key="option.value" :value="option.value">
                    {{ option.label }}
                </option>
            </Select>
            <Select v-model="filters.event" aria-label="Filter by event">
                <option value="">Any event</option>
                <option v-for="option in options.events" :key="option.value" :value="option.value">
                    {{ option.label }}
                </option>
            </Select>
            <Input v-model="filters.from" type="date" aria-label="From date" />
            <Input v-model="filters.to" type="date" aria-label="To date" />
        </div>
        <div v-if="Object.values(filters).some((value) => value !== '')" class="-mt-2 mb-4">
            <button type="button" class="text-sm text-muted underline underline-offset-4 hover:text-ink" @click="reset">
                Clear filters
            </button>
        </div>

        <DataTable :columns="columns" :rows="logs.data" empty="No audit entries match these filters.">
            <template #created_at="{ row }">
                <time class="measured text-xs whitespace-nowrap text-ink-2" :datetime="row.created_at">{{
                    formatDateTime(row.created_at)
                }}</time>
            </template>
            <template #user="{ row }">
                <template v-if="row.user">
                    <p>{{ row.user.name }}</p>
                    <p v-if="row.impersonator" class="text-xs text-muted">by {{ row.impersonator.name }}</p>
                </template>
                <span v-else class="text-muted">System</span>
            </template>
            <template #event="{ row }">
                <Badge :tone="eventTone(row.event)">{{ row.event }}</Badge>
            </template>
            <template #subject="{ row }">
                <span v-if="row.auditable_type" class="measured text-xs"
                    >{{ row.auditable_type }} #{{ row.auditable_id }}</span
                >
                <span v-else class="text-muted">None</span>
            </template>
            <template #ip_address="{ row }">
                <span class="measured text-xs">{{ row.ip_address ?? 'None' }}</span>
            </template>
            <template #actions="{ row }">
                <Button variant="ghost" size="sm" :href="admin(`/audit-logs/${row.id}`)">
                    <Eye class="size-4" aria-hidden="true" />
                    View
                </Button>
            </template>
        </DataTable>

        <Pagination class="mt-4" :links="logs.links" :from="logs.from" :to="logs.to" :total="logs.total" />
    </AppLayout>
</template>
