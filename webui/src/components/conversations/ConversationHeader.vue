<script setup>
import { computed } from 'vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    currentUserId: { type: Number, default: 0 }
});

const conversationName = computed(() => {
    if (props.conversation?.type === "group") {
        return props.conversation.groupName || "Gruppo";
    }

    const other = (props.conversation?.participants || []).find(
        (u) => u.id !== props.currentUserId
    );
    return other?.username || "Chat privata";
});

const conversationAvatar = computed(() => {
    if (props.conversation?.type === 'group') {
        return props.conversation?.groupPhoto?.image || '';
    }

    const other = (props.conversation?.participants || []).find(
        (u) => u.id !== props.currentUserId
    );
    return other?.photoProfile?.image || '';
});
</script>

<template>
    <div class="header">
        <img v-if="conversationAvatar" class="avatar" :src="conversationAvatar" :alt="conversationName" />
        <div class="meta">
            <p class="title">{{ conversationName }}</p>
        </div>
    </div>

</template>

<style scoped>
.header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    border-bottom: 1px solid var(--color-border-soft);
    background: var(--color-surface-page);
}

.avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    display: block;
    flex-shrink: 0;
    border: 1px solid var(--color-border-soft);
}

.meta {
    min-width: 0;
}

.title {
    margin: 0;
    font-weight: 700;
    color: var(--color-text-strong);
    font-family: var(--font-family-base);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}
</style>
