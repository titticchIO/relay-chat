<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import MessageList from '../messages/MessageList.vue';
import ConversationHeader from './ConversationHeader.vue';
import MessageComposer from '../messages/MessageComposer.vue';
import GroupManagement from './GroupManagement.vue';
import axios from '../../services/axios.js';
import MessageComments from '../messages/MessageComments.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    loading: { type: Boolean, default: false }
});

const emit = defineEmits(["send-message", "delete-message", "group-renamed", "members-added", "group-photo-updated", "group-left"]);

const currentUserId = computed(() => Number(sessionStorage.getItem('token') || 0));
const replyTarget = ref(null);

const panelBodyRef = ref(null);
const showGroupManagement = ref(false);

const showForward = ref(false)
const forwardTarget = ref("")
const error = ref("")
const saving = ref(false)
const messageId = ref(null)

const commentTarget = ref(null)
const showComments = ref(false)
const commentAnchor = ref(null)
const commentsPopoverRef = ref(null)

async function scrollToBottom() {
    await nextTick();
    if (!panelBodyRef.value) return;
    panelBodyRef.value.scrollTop = panelBodyRef.value.scrollHeight;
}

async function forwardMessage() {
    try {
        saving.value = true
        error.value = ""
        const token = sessionStorage.getItem("token")
        const targetName = forwardTarget.value.trim()
        if (!token) {
            error.value = "Sessione non valida"
            return
        }
        if (!messageId.value) {
            error.value = "Messaggio non valido"
            return
        }
        if (!targetName) {
            error.value = "Inserisci il nome della conversazione"
            return
        }

        const conversationsRes = await axios.get("/me/conversations",
            { headers: { Authorization: `Bearer ${token}` } }
        )
        const list = Array.isArray(conversationsRes.data?.conversationsPreview)
            ? conversationsRes.data.conversationsPreview
            : []
        const normalizedTarget = targetName.toLowerCase()
        const selectedConversation = list.find(
            (c) => String(c.name || "").toLowerCase() === normalizedTarget
        )
        if (!selectedConversation?.id) {
            error.value = "Conversazione non trovata"
            return
        }

        await axios.post(`/me/messages/${messageId.value}/forward`,
            { conversationIds: [selectedConversation.id] },
            { headers: { Authorization: `Bearer ${token}` } }
        )
        showForward.value = false
        forwardTarget.value = ""
        messageId.value = null
    }
    catch (err) {
        const data = err.response?.data
        error.value = typeof data === "string" && data.trim()
            ? data.trim()
            : data?.error || data?.message || "Errore nell'inoltro del messaggio"
    }
    finally {
        saving.value = false
    }
}

const commentsPopoverStyle = computed(() => {
    const anchor = commentAnchor.value
    if (!anchor) {
        return {
            top: '50%',
            left: '50%',
            transform: 'translate(-50%, -50%)'
        }
    }

    const viewportWidth = typeof window !== 'undefined' ? window.innerWidth : 1280
    const viewportHeight = typeof window !== 'undefined' ? window.innerHeight : 800
    const popoverWidth = 260
    const gap = 10
    const sidePadding = 12

    let left = anchor.isMine
        ? anchor.left - popoverWidth - gap
        : anchor.right + gap
    left = Math.max(sidePadding, Math.min(left, viewportWidth - popoverWidth - sidePadding))

    let top = anchor.top + (anchor.height / 2)
    top = Math.max(56, Math.min(top, viewportHeight - 56))

    return {
        top: `${Math.round(top)}px`,
        left: `${Math.round(left)}px`,
        transform: 'translateY(-50%)'
    }
})

function closeComments() {
    showComments.value = false
    commentTarget.value = null
    commentAnchor.value = null
}

function handleDocumentClick(event) {
    if (!showComments.value) return
    if (commentsPopoverRef.value?.contains(event.target)) return
    closeComments()
}

function handleWindowResize() {
    if (!showComments.value) return
    closeComments()
}

function handlePanelScroll() {
    if (!showComments.value) return
    closeComments()
}

onMounted(() => {
    document.addEventListener('click', handleDocumentClick)
    window.addEventListener('resize', handleWindowResize)
})

onBeforeUnmount(() => {
    document.removeEventListener('click', handleDocumentClick)
    window.removeEventListener('resize', handleWindowResize)
})

watch(
    () => props.conversation?.id,
    async () => {
        replyTarget.value = null;
        showGroupManagement.value = false;
        closeComments();
        await scrollToBottom();
    }
);

watch(
    () => props.conversation?.messages?.length ?? 0,
    async (newLen, oldLen) => {
        if (newLen > oldLen) {
            await scrollToBottom();
        }
    }
);

function handleReply(message) {
    replyTarget.value = message;
}

function handleForwardMessage(message) {
    if (!message?.id) return;
    if (showForward.value && messageId.value === message.id) {
        showForward.value = false
        forwardTarget.value = ""
        error.value = ""
        messageId.value = null
        return
    }

    messageId.value = message.id
    error.value = ""
    showForward.value = true
}

function toggleCommentMessage(payload) {
    const message = payload?.message || payload
    if (!message?.id) return

    if (showComments.value && commentTarget.value?.id === message.id) {
        closeComments()
        return
    }

    commentTarget.value = message
    if (payload?.anchorRect) {
        commentAnchor.value = {
            ...payload.anchorRect,
            isMine: Boolean(payload?.isMine)
        }
    } else {
        commentAnchor.value = null
    }
    showComments.value = true
}

function clearReply() {
    replyTarget.value = null;
}

function handleDeleteMessage(message) {
    if (!props.conversation?.id || !message?.id) return
    if (replyTarget.value?.id === message.id) {
        replyTarget.value = null
    }
    if (commentTarget.value?.id === message.id) {
        closeComments()
    }
    emit("delete-message", {
        conversationId: props.conversation.id,
        messageId: message.id,
        message
    })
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
    emit("group-renamed", {
        conversationId: props.conversation.id,
        groupName
    });
}

function handleMembersAdded(members) {
    if (!props.conversation || !Array.isArray(members)) return;
    emit("members-added", {
        conversationId: props.conversation.id,
        members
    });
}

function handleGroupPhotoUpdated(payload) {
    const conversationId = payload?.conversationId || props.conversation?.id;
    if (!props.conversation || !conversationId) return;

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
                <GroupManagement :conversation="conversation" @renamed="handleGroupRenamed"
                    @members-added="handleMembersAdded" @photo-updated="handleGroupPhotoUpdated"
                    @left-group="handleGroupLeft" />
            </div>
            <div v-if="showForward" class="forward-message">
                <input v-model="forwardTarget" class="forward-input" type="text" placeholder="Nome conversazione"
                    :disabled="saving" @keyup.enter="forwardMessage">
                <button type="button" class="forward-button" :disabled="saving" @click="forwardMessage">
                    {{ saving ? "Inoltro..." : "Inoltra messaggio" }}
                </button>
            </div>
            <p v-if="showForward && error" class="forward-error">{{ error }}</p>
            <div ref="panelBodyRef" class="panel-body" @scroll="handlePanelScroll">
                <MessageList :conversation="conversation" :conversation-type="conversation.type"
                    :current-user-id="currentUserId" @reply="handleReply" @forward="handleForwardMessage"
                    @comment="toggleCommentMessage" @delete="handleDeleteMessage" />
            </div>
            <div v-if="showComments && commentTarget" ref="commentsPopoverRef" class="comments-popover"
                :style="commentsPopoverStyle" @click.stop>
                <MessageComments :message="commentTarget" />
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

.forward-message {
    flex: 0 0 auto;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 10px;
    align-items: center;
    padding: 10px 16px 0;
}

.forward-input {
    width: 100%;
    min-width: 0;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    padding: 10px 12px;
    font-family: var(--font-family-base);
    color: var(--color-text-strong);
    background: rgba(255, 255, 255, 0.82);
}

.forward-input::placeholder {
    color: color-mix(in srgb, var(--color-text-strong) 50%, white 50%);
}

.forward-input:focus {
    outline: 2px solid color-mix(in srgb, var(--color-primary) 35%, white 65%);
    outline-offset: 1px;
}

.forward-button {
    border: 0;
    border-radius: 10px;
    height: 42px;
    min-width: 130px;
    padding: 0 14px;
    background: var(--color-primary);
    color: var(--color-text-on-primary);
    font-family: var(--font-family-base);
    font-weight: 700;
    cursor: pointer;
}

.forward-button:hover:enabled {
    background: var(--color-primary-hover);
}

.forward-button:disabled,
.forward-input:disabled {
    opacity: 0.7;
    cursor: not-allowed;
}

.forward-error {
    margin: 4px 16px 0;
    font-size: 0.78rem;
    color: var(--color-error);
}

.comments-popover {
    position: fixed;
    z-index: 40;
    width: min(260px, calc(100vw - 24px));
    max-height: min(60vh, 320px);
    overflow-y: auto;
    border: 1px solid var(--color-border-soft);
    border-radius: 12px;
    background: color-mix(in srgb, white 92%, var(--color-surface-page) 8%);
    box-shadow: 0 12px 28px rgba(0, 0, 0, 0.18);
}

@media (max-width: 720px) {
    .forward-message {
        grid-template-columns: 1fr;
    }

    .forward-button {
        width: 100%;
        min-width: 0;
    }
}
</style>
