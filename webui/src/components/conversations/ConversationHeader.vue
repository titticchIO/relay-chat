<script setup>
import { computed } from 'vue';
import editButton from '../../assets/edit-button.svg';

const props = defineProps({
    conversation: { type: Object, default: null },
    currentUserId: { type: Number, default: 0 }
});

const emit = defineEmits(["edit-group"]);
function editGroup() {
    if (!props.conversation) return;
    emit("edit-group", props.conversation);
}

const defaultGroupAvatar = '/storage/standard/group_photo.png';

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
        return props.conversation?.groupPhoto?.image || defaultGroupAvatar;
    }

    const other = (props.conversation?.participants || []).find(
        (u) => u.id !== props.currentUserId
    );
    return other?.photoProfile?.image || '';
});

const groupMembersLabel = computed(() => {
    if (props.conversation?.type !== 'group') {
        return '';
    }

    const members = props.conversation?.members || props.conversation?.participants || [];
    const names = members
        .map((member) => {
            if (!member?.username) return '';
            return member.id === props.currentUserId ? 'Tu' : member.username;
        })
        .filter(Boolean);

    return names.join(', ');
});
</script>

<template>
    <div class="header">
        <img v-if="conversationAvatar" class="avatar" :src="conversationAvatar" :alt="conversationName" />
        <div class="meta">
            <p class="title">{{ conversationName }}</p>
            <p v-if="groupMembersLabel" class="members">{{ groupMembersLabel }}</p>
        </div>
        <div v-if="conversation?.type === 'group'" class="edit-anchor">
            <button type="button" class="edit-button" aria-label="Gestisci gruppo" @click="editGroup">
                <img :src="editButton" class="edit-button-icon" alt="" />
            </button>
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
    flex: 1;
    min-width: 0;
}

.edit-anchor {
    position: relative;
    margin-left: auto;
    flex-shrink: 0;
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

.members {
    margin: 2px 0 0;
    color: var(--color-text-muted, rgba(15, 23, 42, 0.68));
    font-size: 0.78rem;
    line-height: 1.3;
    font-family: var(--font-family-base);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.edit-button {
    width: 34px;
    height: 34px;
    padding: 0;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    background: var(--color-surface-page);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    flex-shrink: 0;
}

.edit-button:hover {
    background: var(--color-surface-hover);
}

.edit-button:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 1px;
}

.edit-button-icon {
    width: 16px;
    height: 16px;
    display: block;
}
</style>
