<script setup>
import { computed } from 'vue';

const props = defineProps({
    message: { type: Object, required: true },
    repliedMessage: { type: Object, default: null },
    conversationType: { type: String, default: "private" },
    currentUserId: { type: Number, default: 0 }
});
const emit = defineEmits(["reply", "forward", "comment", "delete"]);

const isMine = computed(() => props.message?.sender?.id === props.currentUserId); // controlla se è mio
const showSender = computed(() => props.conversationType === 'group' && !isMine.value);
const replyData = computed(() => {
    if (props.message?.reply) {
        const baseReply = props.message.reply;
        if (props.repliedMessage) {
            return {
                id: baseReply.id ?? props.repliedMessage.id,
                message: baseReply.message || props.repliedMessage.message,
                media: baseReply.media?.length ? baseReply.media : props.repliedMessage.media,
                sender: baseReply.sender || props.repliedMessage.sender
            };
        }
        return baseReply;
    }

    if (props.message?.repliedTo) {
        if (props.repliedMessage) {
            return {
                id: props.repliedMessage.id,
                message: props.repliedMessage.message,
                media: props.repliedMessage.media,
                sender: props.repliedMessage.sender
            };
        }
        return { id: props.message.repliedTo };
    }

    return null;
});
const replyPreviewText = computed(() => {
    const reply = replyData.value;
    if (!reply) return '';
    const hasMedia = Boolean(reply.media?.length);
    if (reply.message) {
        return hasMedia ? `📷 ${reply.message}` : reply.message;
    }
    if (hasMedia) return '📷 Media allegata';
    return 'Messaggio non disponibile';
});
const replyAuthor = computed(() => {
    const reply = replyData.value;
    if (!reply) return '';
    if (reply.sender?.username) return reply.sender.username;
    if (reply.id) return `Messaggio #${reply.id}`;
    return 'Messaggio originale';
});
const hasMessageText = computed(() => Boolean(props.message?.message?.trim()));
const reactionsCount = computed(() => Number(props.message?.reactionsCount || 0));
const hasReactions = computed(() => reactionsCount.value > 0);
const showReadReceipt = computed(() => isMine.value);
const receiptLabel = computed(() => {  // mostra ✓ per inviato e ✓✓ per letto, solo se è un mio messaggio
    if (!showReadReceipt.value) return '';
    return props.message?.isRead ? '✓✓' : '✓';
});
const formattedTimestamp = computed(() => {
    const raw = props.message?.timestamp;
    if (!raw) return '';

    const date = new Date(raw);
    if (Number.isNaN(date.getTime())) return '';

    return new Intl.DateTimeFormat('it-IT', {
        hour: '2-digit',
        minute: '2-digit'
    }).format(date);
});

function selectReply() {
    emit("reply", props.message);
}

function forwardMessage() {
    emit("forward", props.message);
}

function commentMessage(event) {
    const target = event?.currentTarget;
    const rect = target?.getBoundingClientRect?.();
    emit("comment", {
        message: props.message,
        isMine: isMine.value,
        anchorRect: rect
            ? {
                top: rect.top,
                left: rect.left,
                right: rect.right,
                height: rect.height
            }
            : null
    });
}

function requestDeleteMessage() {
    if (!isMine.value || !props.message?.id) return
    const confirmed = window.confirm("Vuoi eliminare questo messaggio?")
    if (!confirmed) return
    emit("delete", props.message)
}
</script>

<template>
    <div :class="['msg-row', isMine ? 'mine' : 'other']">
        <img v-if="showSender" class="sender-avatar" :src="props.message.sender?.photoProfile?.image"
            :alt="props.message.sender?.username || 'avatar'" />

        <div class="bubble">
            <p v-if="showSender" class="sender">{{ props.message.sender?.username }}</p>
            <p v-if="props.message.isForwarded" class="forwarded-label">Inoltrato</p>
            <div v-if="replyData" class="reply-preview">
                <p class="reply-author">{{ replyAuthor }}</p>
                <p class="reply-text">{{ replyPreviewText }}</p>
            </div>
            <p v-if="hasMessageText" class="text">{{ props.message.message }}</p>
            <img v-if="props.message.media?.length" class="message-media" :class="{ 'no-text': !hasMessageText }"
                :src="props.message.media[0].image" alt="Media allegata" />
            <div class="meta-row">
                <button type="button" class="reply-forward-comment-delete" aria-label="Rispondi al messaggio"
                    title="Rispondi" @click="selectReply">
                    ↩
                </button>
                <button type="button" class="reply-forward-comment-delete" aria-label="Inoltra il messaggio"
                    title="Inoltra" @click="forwardMessage">
                    ➔
                </button>
                <button type="button"
                    :class="['reply-forward-comment-delete', 'comment-action', { 'has-reactions': hasReactions }]"
                    :aria-label="hasReactions ? `Commenta il messaggio, ${reactionsCount} reazioni presenti` : 'Commenta il messaggio'"
                    :title="hasReactions ? `Commenta (${reactionsCount} reazioni)` : 'Commenta'"
                    @click.stop="commentMessage">
                    ☻
                    <span v-if="hasReactions" class="reaction-indicator" aria-hidden="true"></span>
                </button>
                <button v-if="isMine" type="button" class="reply-forward-comment-delete delete-action"
                    aria-label="Elimina il messaggio" title="Elimina" @click="requestDeleteMessage">
                    ✖
                </button>
                <span v-if="receiptLabel" :class="['receipt', props.message?.isRead ? 'read' : 'sent']">{{ receiptLabel
                }}</span>
                <p v-if="formattedTimestamp" class="timestamp">{{ formattedTimestamp }}</p>
            </div>
        </div>
    </div>
</template>

<style scoped>
.msg-row {
    display: flex;
    width: 100%;
    margin: 6px 0;
    align-items: center;
    gap: 8px;
}

.msg-row.mine {
    justify-content: flex-end;
}

.msg-row.other {
    justify-content: flex-start;
}

.sender-avatar {
    width: 30px;
    height: 30px;
    border-radius: 50%;
    object-fit: cover;
    display: block;
    flex-shrink: 0;
    border: 1px solid var(--color-border-soft);
}

.bubble {
    position: relative;
    width: fit-content;
    max-width: 78%;
    padding: 9px 12px;
    border-radius: 14px;
    word-break: break-word;
    line-height: 1.35;
    font-family: var(--font-family-base);
}

.msg-row.mine .bubble {
    background: var(--color-primary);
    color: var(--color-text-on-primary);
    border-bottom-right-radius: 4px;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.12);
}

.msg-row.other .bubble {
    background: var(--color-surface-hover);
    background: color-mix(in srgb, var(--color-surface-hover) 82%, var(--color-accent) 18%);
    color: var(--color-text-strong);
    border: 1px solid var(--color-border-soft);
    border-bottom-left-radius: 4px;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
}

.sender {
    margin: 0 0 4px;
    font-size: 0.75rem;
    font-weight: 700;
    opacity: 0.9;
}

.forwarded-label {
    margin: 0 0 6px;
    font-size: 0.66rem;
    line-height: 1.2;
    font-weight: 700;
    letter-spacing: 0.02em;
    opacity: 0.9;
}

.msg-row.mine .forwarded-label {
    color: rgba(255, 255, 255, 0.92);
}

.msg-row.other .forwarded-label {
    color: var(--color-text-strong);
}

.text {
    margin: 0;
}

.reply-preview {
    margin: 0 0 6px;
    padding: 6px 8px;
    border-left: 3px solid currentColor;
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.16);
}

.msg-row.other .reply-preview {
    background: rgba(0, 0, 0, 0.06);
}

.reply-author {
    margin: 0;
    font-size: 0.68rem;
    font-weight: 700;
    line-height: 1.15;
}

.reply-text {
    margin: 2px 0 0;
    font-size: 0.72rem;
    opacity: 0.9;
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.message-media {
    display: block;
    width: auto;
    max-width: min(100%, 170px);
    max-height: 170px;
    height: auto;
    margin: 6px auto 0;
    border-radius: 10px;
    object-fit: contain;
    border: 1px solid var(--color-border-soft);
}

.message-media.no-text {
    margin-top: 0;
}

.meta-row {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: 6px;
    margin-top: 4px;
}

.reply-forward-comment-delete {
    position: relative;
    border: 0;
    background: transparent;
    color: inherit;
    opacity: 0.8;
    font-size: 0.75rem;
    line-height: 1;
    padding: 0;
    cursor: pointer;
}

.reply-forward-comment-delete:hover {
    opacity: 1;
}

.comment-action.has-reactions {
    opacity: 1;
}

.reaction-indicator {
    position: absolute;
    top: -3px;
    right: -3px;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #ef4444;
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.9);
}

.msg-row.other .reaction-indicator {
    box-shadow: 0 0 0 1px color-mix(in srgb, var(--color-surface-hover) 82%, var(--color-accent) 18%);
}

.delete-action {
    color: color-mix(in srgb, var(--color-error) 75%, currentColor 25%);
}

.delete-action:hover {
    color: var(--color-error);
}

.timestamp {
    margin: 0;
    font-size: 0.6rem;
    text-align: right;
    line-height: 1;
    opacity: 0.75;
}

.receipt {
    font-size: 0.68rem;
    line-height: 1;
    letter-spacing: -0.08em;
    opacity: 0.9;
}

.receipt.read {
    color: #bfdbfe;
}

.msg-row.other .receipt.read {
    color: var(--color-primary);
}
</style>
