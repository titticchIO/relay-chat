<script setup>
import { computed, nextTick, ref, watch } from 'vue';
import MessageList from '../messages/MessageList.vue';
import ConversationHeader from './ConversationHeader.vue';
import MessageComposer from '../messages/MessageComposer.vue';
import GroupManagement from './GroupManagement.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    loading: { type: Boolean, default: false }
});

const emit = defineEmits(["send-message", "group-renamed", "group-photo-updated", "group-left"]);

const currentUserId = computed(() => Number(sessionStorage.getItem('token') || 0));
const replyTarget = ref(null);
const panelBodyRef = ref(null);
const showGroupManagement = ref(false);

async function scrollToBottom() {
    await nextTick();
    if (!panelBodyRef.value) return;
    panelBodyRef.value.scrollTop = panelBodyRef.value.scrollHeight;
}

watch(
    () => props.conversation?.id,
    async () => {
        replyTarget.value = null;
        showGroupManagement.value = false;
        await scrollToBottom();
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

function toggleGroupManagement() {
    showGroupManagement.value = !showGroupManagement.value;
}

function handleGroupRenamed(groupName) {
    if (!props.conversation) return;
    props.conversation.groupName = groupName;
    emit("group-renamed", {
        conversationId: props.conversation.id,
        groupName
    });
}

function handleMembersAdded(members) {
    if (!props.conversation || !Array.isArray(members)) return;
    props.conversation.members = members;
    props.conversation.participants = members;
}

function handleGroupPhotoUpdated(payload) {
    const conversationId = payload?.conversationId || props.conversation?.id;
    if (!props.conversation || !conversationId) return;

    props.conversation.groupPhoto = payload?.groupPhoto || null;
    emit("group-photo-updated", {
        conversationId,
        groupPhoto: payload?.groupPhoto || null
    });
}

function handleGroupLeft(payload) {
    const conversationId = payload?.conversationId || props.conversation?.id;
    if (!conversationId) return;
    showGroupManagement.value = false;
    emit("group-left", { conversationId });
}
</script>

<template>
    <section class="panel">
        <p v-if="!conversation" class="empty-state">Seleziona una conversazione</p>
        <template v-else>
            <div class="panel-header">
                <ConversationHeader :conversation="conversation" :current-user-id="currentUserId"
                    @edit-group="toggleGroupManagement" />
            </div>
            <div v-if="showGroupManagement" class="group-management-slot">
                <GroupManagement
                    :conversation="conversation"
                    @renamed="handleGroupRenamed"
                    @members-added="handleMembersAdded"
                    @photo-updated="handleGroupPhotoUpdated"
                    @left-group="handleGroupLeft"
                />
            </div>
            <div ref="panelBodyRef" class="panel-body">
                <MessageList :conversation="conversation" :conversation-type="conversation.type"
                    :current-user-id="currentUserId" @reply="handleReply" />
            </div>
            <div class="panel_bottom">
                <MessageComposer :conversation="conversation" :reply-to="replyTarget" @send-message="handleSendMessage"
                    @cancel-reply="clearReply" />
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

.group-management-slot {
    flex: 0 0 auto;
    display: flex;
    justify-content: flex-end;
    padding: 6px 14px 0;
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
