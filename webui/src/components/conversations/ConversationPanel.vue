<script setup>
import { computed } from 'vue';
import MessageList from '../messages/MessageList.vue';
import ConversationHeader from './ConversationHeader.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    loading: { type: Boolean, default: false }
})

const currentUserId = computed(() => Number(localStorage.getItem('token') || 0));
</script>

<template>
    <section class="panel">
        <p v-if="!conversation" class="empty-state">Seleziona una conversazione</p>
        <template v-else>
            <div class="panel-header">
                <ConversationHeader :conversation="conversation" :current-user-id="currentUserId" />
            </div>
            <div class="panel-body">
                <MessageList :conversation="conversation" :conversation-type="conversation.type"
                    :current-user-id="currentUserId" />
            </div>
        </template>
    </section>
</template>

<style scoped>
.panel {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
    height: 100vh;
    overflow: hidden;
    background: var(--color-surface-page);
    background: color-mix(in srgb, var(--color-surface-page) 72%, white 28%);
}

.panel-header {
    flex: 0 0 auto;
    background-color: white;
}

.panel-body {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 24px;
}

.empty-state {
    margin: auto;
    color: var(--color-text-strong);
    font-family: var(--font-family-base);
}
</style>
