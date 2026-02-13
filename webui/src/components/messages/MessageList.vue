<script setup>
import MessageItem from './MessageItem.vue';

const props = defineProps({
    conversation: { type: Object, default: null },
    conversationType: { type: String, default: "private" },
    currentUserId: { type: Number, default: 0 }
})
</script>

<template>
    <ul>
        <li v-for="message in conversation?.messages ?? []" :key="message.id">
            <MessageItem
                :message="message"
                :conversation-type="conversationType"
                :current-user-id="currentUserId"
            />
        </li>
    </ul>
</template>

<style></style>
