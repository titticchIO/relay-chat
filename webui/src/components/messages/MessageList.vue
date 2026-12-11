<script setup>
import { computed } from 'vue';
import MessageItem from './MessageItem.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    conversationType: { type: String, default: "private" },
    currentUserId: { type: Number, default: 0 }
});
const emit = defineEmits(["reply", "forward", "comment", "delete"]);

const messages = computed(() => props.conversation?.messages ?? []);
const messagesById = computed(() => {
    return Object.fromEntries(messages.value.map((message) => [message.id, message]));
});
</script>

<template>
    <ul>
        <li v-for="message in messages" :key="message.id">
            <MessageItem :message="message"
                :replied-message="messagesById[message.reply?.id ?? message.repliedTo] ?? null"
                :conversation-type="conversationType" :current-user-id="currentUserId" @reply="emit('reply', $event)"
                @forward="emit('forward', $event)" @comment="emit('comment', $event)" @delete="emit('delete', $event)" />
        </li>
    </ul>
</template>

<style scoped>
ul {
    list-style: none;
    margin: 0;
    padding: 0;
}
</style>
