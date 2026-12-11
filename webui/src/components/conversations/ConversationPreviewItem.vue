<script setup>
import { computed } from "vue"

const props = defineProps({
    conversation: { type: Object, required: true }
})

const formattedTimestamp = computed(() => {
    const raw = props.conversation.timestamp
    if (!raw) return ""

    const date = new Date(raw)
    if (Number.isNaN(date.getTime())) return ""

    const now = new Date()
    const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
    const startOfMessageDay = new Date(date.getFullYear(), date.getMonth(), date.getDate())
    const dayDiff = Math.round((startOfToday - startOfMessageDay) / 86400000)

    if (dayDiff === 0) {
        return new Intl.DateTimeFormat("it-IT", {
            hour: "2-digit",
            minute: "2-digit"
        }).format(date)
    }

    if (dayDiff === 1) {
        return "Ieri"
    }

    return new Intl.DateTimeFormat("it-IT", {
        day: "2-digit",
        month: "2-digit",
        year: "2-digit"
    }).format(date)
})

const previewText = computed(() => {
    const lastMessage = String(props.conversation.lastMessage || "").trim()
    const lastSender = String(props.conversation.lastSender || "").trim()

    if (!lastMessage) {
        return ""
    }

    return lastSender ? `${lastSender}: ${lastMessage}` : lastMessage
})

const showTimestamp = computed(() => Boolean(previewText.value && formattedTimestamp.value))

const emit = defineEmits(["select"])
</script>

<template>
    <button class="convbutton" @click="emit('select', conversation.id)">
        <img class="avatar" :src="conversation.conversationPhoto?.image" />
        <div class="convcontent">
            <div class="top">
                <span class="name">{{ conversation.name || conversation.groupName || "Conversazione" }}</span>
                <span v-if="showTimestamp" class="time">{{ formattedTimestamp }}</span>
            </div>
            <p v-if="previewText" class="bottom">{{ previewText }}</p>
        </div>
    </button>


</template>

<style scoped>
.convbutton {
    appearance: none;
    background: var(--color-surface-page);
    border: 0;
    cursor: pointer;
    display: grid;
    grid-template-columns: 44px 1fr;
    column-gap: 10px;
    align-items: center;
    width: 100%;
    padding: 18px 12px;
    box-sizing: border-box;
    text-align: left;
    border-radius: 12px;
    margin: 4px auto;
    transition: background-color 0.2s ease, border-color 0.2s ease;
}

.convbutton:hover {
    background-color: var(--color-surface-hover);
}

.convbutton:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 1px;
}

.top {
    display: flex;
    justify-content: space-between;
    margin: 0
}

.bottom {
    margin: 0;
}

.convcontent {
    display: flex;
    flex-direction: column;
    gap: 6px;
    font-family: var(--font-family-base);
}

.name {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
    margin: 0;
    font-weight: bold;
    color: var(--color-text-strong);
}

.time {
    flex-shrink: 0;
    margin-left: 10px;
    margin: 0;
    color: var(--color-text-strong);
}

.bottom {
    color: var(--color-text-strong);
}

.avatar {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    object-fit: cover;
    display: block;
}
</style>
