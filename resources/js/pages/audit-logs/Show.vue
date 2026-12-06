<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { ArrowLeft } from 'lucide-vue-next';
import { computed } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import { eventTone, formatDateTime } from '@/composables/useFormat';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AuditLog } from '@/types';

const props = defineProps<{ log: AuditLog }>();

const changes = computed(() => {
    const before = props.log.old_values ?? {};
    const after = props.log.new_values ?? {};
    const keys = [...new Set([...Object.keys(before), ...Object.keys(after)])].sort();

    return keys.map((key) => ({
        key,
        before: key in before ? show(before[key]) : null,
        after: key in after ? show(after[key]) : null,
    }));
});

function show(value: unknown): string {
    if (value === null) return 'null';
    if (typeof value === 'string') return value;

    return JSON.stringify(value);
}
</script>

<template>
    <AppLayout :title="`Audit log #${log.id}`">
        <template #actions>
            <Button variant="secondary" :href="admin('/audit-logs')">
                <ArrowLeft class="size-4" aria-hidden="true" />
                Back
            </Button>
        </template>

        <div class="grid max-w-5xl gap-6">
            <dl
                class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 text-sm sm:grid-cols-3 dark:border-zinc-800 dark:bg-zinc-900"
            >
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">Event</dt>
                    <dd class="mt-1"><Badge :tone="eventTone(log.event)">{{ log.event }}</Badge></dd>
                </div>
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">Subject</dt>
                    <dd class="mt-1 font-mono text-xs">
                        {{ log.auditable_type ? `${log.auditable_type} #${log.auditable_id}` : '—' }}
                    </dd>
                </div>
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">When</dt>
                    <dd class="mt-1">{{ formatDateTime(log.created_at) }}</dd>
                </div>
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">User</dt>
                    <dd class="mt-1">{{ log.user ? `${log.user.name} (${log.user.email})` : 'System' }}</dd>
                </div>
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">IP address</dt>
                    <dd class="mt-1 font-mono text-xs">{{ log.ip_address ?? '—' }}</dd>
                </div>
                <div>
                    <dt class="text-zinc-500 dark:text-zinc-400">User agent</dt>
                    <dd class="mt-1 text-xs break-words text-zinc-600 dark:text-zinc-400">
                        {{ log.user_agent ?? '—' }}
                    </dd>
                </div>
            </dl>

            <div
                class="overflow-x-auto rounded-xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900"
            >
                <table class="w-full text-left text-sm">
                    <thead
                        class="border-b border-zinc-200 text-xs text-zinc-500 uppercase dark:border-zinc-800 dark:text-zinc-400"
                    >
                        <tr>
                            <th scope="col" class="px-4 py-3 font-medium">Field</th>
                            <th scope="col" class="px-4 py-3 font-medium">Before</th>
                            <th scope="col" class="px-4 py-3 font-medium">After</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-zinc-100 font-mono text-xs dark:divide-zinc-800">
                        <tr v-for="change in changes" :key="change.key">
                            <th scope="row" class="px-4 py-3 font-medium">{{ change.key }}</th>
                            <td class="px-4 py-3 break-all">
                                <span
                                    v-if="change.before !== null"
                                    class="rounded bg-red-50 px-1 text-red-700 dark:bg-red-950 dark:text-red-300"
                                >
                                    {{ change.before }}
                                </span>
                                <span v-else class="text-zinc-400">—</span>
                            </td>
                            <td class="px-4 py-3 break-all">
                                <span
                                    v-if="change.after !== null"
                                    class="rounded bg-emerald-50 px-1 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                                >
                                    {{ change.after }}
                                </span>
                                <span v-else class="text-zinc-400">—</span>
                            </td>
                        </tr>
                        <tr v-if="changes.length === 0">
                            <td colspan="3" class="px-4 py-8 text-center font-sans text-zinc-500">
                                This event recorded no field values.
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </AppLayout>
</template>
