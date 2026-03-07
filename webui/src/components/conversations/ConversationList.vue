<script setup>
import ConversationPreviewItem from './ConversationPreviewItem.vue';
import MyProfileBar from './MyProfileBar.vue';
import NewConversation from './NewConversation.vue';
import newIcon from '../../assets/new.svg';
import { ref } from 'vue';

const newConversation = ref(false);
const props = defineProps({
    items: { type: Array, default: () => [] },
    loading: { type: Boolean, default: false },
    profile: { type: Object, default: null }
})

const emit = defineEmits(["select", "profile-updated", "conversation-created"])

function handleConversationCreated(conversation) {
    newConversation.value = false
    emit('conversation-created', conversation)
}
</script>

<template>
    <div v-if="newConversation">
        <NewConversation @close="newConversation = false" @created="handleConversationCreated" />
    </div>
    <div>
        <aside class="barralaterale">
            <MyProfileBar :profile="props.profile" @profile-updated="emit('profile-updated', $event)" />
            <ul>
                <li v-for="c in props.items" :key=c.id class="conv">
                    <ConversationPreviewItem :conversation="c" @select="emit('select', $event)" />
                </li>
            </ul>
            <button class="new-conversation-fab" type="button" aria-label="Nuova conversazione"
                @click="newConversation = true">
                <img :src="newIcon" alt="" class="new-conversation-icon" />
            </button>
        </aside>
    </div>
</template>

<style>
.barralaterale {
    position: relative;
    width: clamp(280px, 30vw, 420px);
    flex: 0 0 clamp(280px, 30vw, 420px);
    height: 100vh;
    overflow-y: auto;
    border-right: 1px solid var(--color-border-soft);
    background: var(--color-surface-page);
}

ul {
    list-style: none;
    margin: 0;
    padding: 0 5px 92px;
}

.new-conversation-fab {
    position: absolute;
    right: 16px;
    bottom: 18px;
    z-index: 2;
    width: 56px;
    height: 56px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--color-primary);
    box-shadow: 0 14px 28px rgba(15, 23, 42, 0.18);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.18s ease;
}

.new-conversation-fab:hover {
    transform: translateY(-1px);
    box-shadow: 0 18px 32px rgba(15, 23, 42, 0.2);
}

.new-conversation-fab:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
}

.new-conversation-icon {
    width: 24px;
    height: 24px;
    display: block;
}
</style>
