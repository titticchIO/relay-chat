<script setup>
import { computed, ref, watch } from 'vue';
import MessageList from '../messages/MessageList.vue';
import ConversationHeader from './ConversationHeader.vue';
import MessageComposer from '../messages/MessageComposer.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    loading: { type: Boolean, default: false }
});

const emit = defineEmits(["send-message"]);

const currentUserId = computed(() => Number(localStorage.getItem('token') || 0));
const replyTarget = ref(null);

watch(
    () => props.conversation?.id,
    () => {
        replyTarget.value = null;
    }
);

function handleReply(message) {
    replyTarget.value = message;
}

function clearReply() {
    replyTarget.value = null;
}

function handleSendMessage(payload) {
    if (!props.conversation?.id) return;
    emit("send-message", {
        conversationId: props.conversation.id,
        message: payload.message,
        photo: payload.photo,
        replyTo: payload.replyTo,
        replyMessage: replyTarget.value
    });
    replyTarget.value = null;
}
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
                    :current-user-id="currentUserId"
                    @reply="handleReply" />
            </div>
            <div class="panel_bottom">
                <MessageComposer
                    :conversation="conversation"
                    :reply-to="replyTarget"
                    @send-message="handleSendMessage"
                    @cancel-reply="clearReply"
                />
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
    scrollbar-width: thin;
    scrollbar-color: var(--color-primary) transparent;
}

.panel-body::-webkit-scrollbar {
    width: 10px;
}

.panel-body::-webkit-scrollbar-thumb {
    background: var(--color-primary);
    border-radius: 999px;
}

.empty-state {
    margin: auto;
    color: var(--color-text-strong);
    font-family: var(--font-family-base);
}

.panel_bottom {
    flex: 0 0 auto;
    padding: 12px 16px;
}
</style>
