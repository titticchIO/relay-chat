<script setup>
import { computed } from 'vue';

const props = defineProps({
    message: { type: Object, required: true },
    conversationType: { type: String, default: "private" },
    currentUserId: { type: Number, default: 0 }
});

const isMine = computed(() => props.message?.sender?.id === props.currentUserId);
const showSender = computed(() => props.conversationType === 'group' && !isMine.value);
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
</script>

<template>
    <div :class="['msg-row', isMine ? 'mine' : 'other']">
        <img v-if="showSender" class="sender-avatar" :src="props.message.sender?.photoProfile?.image"
            :alt="props.message.sender?.username || 'avatar'" />

        <div class="bubble">
            <p v-if="showSender" class="sender">{{ props.message.sender?.username }}</p>
            <p class="text">{{ props.message.message }}</p>
            <p v-if="formattedTimestamp" class="timestamp">{{ formattedTimestamp }}</p>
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

.text {
    margin: 0;
}

.timestamp {
    margin: 4px 0 0;
    font-size: 0.6rem;
    text-align: right;
    line-height: 1;
    opacity: 0.75;
}
</style>
