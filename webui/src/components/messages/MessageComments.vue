<script setup>
import axios from '../../services/axios.js';
import { ref, watch, computed, onMounted, onBeforeUnmount } from 'vue';

const props = defineProps({
    message: { type: Object, required: true }
})

const comments = ref([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const commentsPollInFlight = ref(false)

const COMMENTS_POLL_INTERVAL_MS = 1500
let commentsPollTimer = null

function extractErrorMessage(err, fallback) {
    const data = err?.response?.data
    if (typeof data === "string" && data.trim()) return data.trim()
    return data?.error || data?.message || fallback
}

const emojiChoices = ['👍', '❤️', '😂', '😮', '😢', '🔥', '👏', '🙏']
const currentUserId = computed(() => Number(sessionStorage.getItem('token') || 0))
const myComment = computed(() => comments.value.find((comment) => comment.user === currentUserId.value) || null)
const selectedEmoji = computed(() => myComment.value?.emoticon || '')
const orderedComments = computed(() => {
    const mine = []
    const others = []
    for (const comment of comments.value) {
        if (isMyComment(comment)) {
            mine.push(comment)
            continue
        }
        others.push(comment)
    }
    return [...mine, ...others]
})

function isMyComment(comment) {
    return Number(comment.user) === currentUserId.value
}

function formatCommentUser(comment) {
    return isMyComment(comment)
        ? 'Tu'
        : (comment.username || `Utente #${comment.user}`)
}

async function loadComments({ showLoading = true } = {}) {
    if (!props.message?.id) return
    if (showLoading) {
        loading.value = true
    }
    error.value = ''
    try {
        const token = sessionStorage.getItem('token')
        const res = await axios.get(`/me/messages/${props.message.id}/comments`,
            { headers: { Authorization: `Bearer ${token}` } }
        )
        comments.value = Array.isArray(res.data?.comments) ? res.data.comments : []
    }
    catch (err) {
        error.value = extractErrorMessage(err, 'Errore nel caricamento commenti')
    }
    finally {
        if (showLoading) {
            loading.value = false
        }
    }

}

function stopCommentsPolling() {
    if (commentsPollTimer) {
        window.clearTimeout(commentsPollTimer)
        commentsPollTimer = null
    }
}

function scheduleCommentsPolling() {
    stopCommentsPolling()
    if (!props.message?.id || document.hidden) return
    commentsPollTimer = window.setTimeout(pollComments, COMMENTS_POLL_INTERVAL_MS)
}

async function pollComments() {
    if (!props.message?.id || document.hidden) return

    if (commentsPollInFlight.value || saving.value) {
        scheduleCommentsPolling()
        return
    }

    commentsPollInFlight.value = true
    try {
        await loadComments({ showLoading: false })
    } finally {
        commentsPollInFlight.value = false
        scheduleCommentsPolling()
    }
}

watch(
    () => props.message?.id,
    () => {
        stopCommentsPolling()
        comments.value = []
        loadComments({ showLoading: true }).finally(() => {
            scheduleCommentsPolling()
        })
    },
    { immediate: true }
)

onBeforeUnmount(() => {
    stopCommentsPolling()
    document.removeEventListener("visibilitychange", handleVisibilityChange)
})

function handleVisibilityChange() {
    stopCommentsPolling()

    if (document.hidden) {
        return
    }

    loadComments({ showLoading: false }).finally(() => {
        scheduleCommentsPolling()
    })
}

onMounted(() => {
    document.addEventListener("visibilitychange", handleVisibilityChange)
})

async function selectEmoji(emoji) {
    if (!props.message?.id || saving.value) return

    const token = sessionStorage.getItem('token')
    if (!token) {
        error.value = 'Sessione non valida'
        return
    }

    saving.value = true
    error.value = ''

    try {
        const headers = { Authorization: `Bearer ${token}` }
        const currentComment = myComment.value
        const currentEmoji = currentComment?.emoticon || ''

        if (currentComment && currentEmoji === emoji) {
            await axios.delete(`/me/messages/${props.message.id}/comments/${currentComment.id}`, { headers })
            await loadComments()
            scheduleCommentsPolling()
            return
        }

        if (currentComment) {
            await axios.delete(`/me/messages/${props.message.id}/comments/${currentComment.id}`, { headers })
        }

        await axios.post(
            `/me/messages/${props.message.id}/comments`,
            { emoticon: emoji },
            { headers }
        )

        await loadComments()
        scheduleCommentsPolling()
    } catch (err) {
        error.value = extractErrorMessage(err, 'Errore durante il salvataggio della reazione')
    } finally {
        saving.value = false
    }
}
</script>

<template>
    <div class="comments-box">
        <div class="emoji-picker">
            <button v-for="emoji in emojiChoices" :key="emoji" @click="selectEmoji(emoji)" :disabled="saving"
                class="emoji-btn" :class="{ active: selectedEmoji === emoji }" :aria-label="`Reazione ${emoji}`">
                <span class="emoji-glyph">{{ emoji }}</span>
            </button>
        </div>
        <div>
            <p v-if="loading">Caricamento commenti...</p>
            <p v-else-if="error" class="comments-error">{{ error }}</p>
            <p v-else-if="!comments.length">Nessun commento.</p>
            <ul v-else class="comments-list">
                <li v-for="comment in orderedComments" :key="comment.id" :class="{ mine: isMyComment(comment) }">
                    <span class="emoji">{{ comment.emoticon }}</span>
                    <span class="user">{{ formatCommentUser(comment) }}</span>
                    <span v-if="isMyComment(comment)" class="you-badge">la tua</span>
                </li>
            </ul>
        </div>
    </div>

</template>

<style scoped>
.comments-box {
    padding: 10px;
    font-family: var(--font-family-base);
    color: var(--color-text-strong);
}

.emoji-picker {
    display: grid;
    grid-template-columns: repeat(8, minmax(0, 1fr));
    gap: 4px;
    padding: 4px;
    margin-bottom: 10px;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    background: color-mix(in srgb, var(--color-surface-page) 72%, white 28%);
}

.emoji-btn {
    appearance: none;
    width: 100%;
    min-height: 36px;
    padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    line-height: 0;
    border: 1px solid color-mix(in srgb, var(--color-border-soft) 76%, white 24%);
    border-radius: 9px;
    background: rgba(255, 255, 255, 0.86);
    cursor: pointer;
    transition: transform 0.14s ease, border-color 0.14s ease, background-color 0.14s ease;
}

.emoji-glyph {
    display: block;
    font-size: 1.15rem;
    line-height: 1;
    font-family: "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif;
    transform: translateY(-1px);
}

.emoji-btn:hover:not(:disabled) {
    transform: translateY(-1px);
    border-color: color-mix(in srgb, var(--color-primary) 45%, var(--color-border-soft) 55%);
    background: color-mix(in srgb, var(--color-surface-hover) 70%, white 30%);
}

.emoji-btn:focus-visible {
    outline: 2px solid color-mix(in srgb, var(--color-primary) 60%, white 40%);
    outline-offset: 1px;
}

.emoji-btn.active {
    border-color: color-mix(in srgb, var(--color-primary) 65%, var(--color-border-soft) 35%);
    background: color-mix(in srgb, var(--color-primary) 18%, white 82%);
    transform: translateY(-1px);
}

.emoji-btn:disabled {
    cursor: not-allowed;
    opacity: 0.7;
}

.comments-list {
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.comments-list li {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: 6px;
    padding: 6px 8px;
    border: 1px solid var(--color-border-soft);
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.75);
}

.comments-list li.mine {
    border-color: color-mix(in srgb, var(--color-primary) 40%, var(--color-border-soft) 60%);
    background: color-mix(in srgb, var(--color-surface-hover) 78%, white 22%);
}

.emoji {
    font-size: 1rem;
    line-height: 1;
    font-family: "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif;
}

.user {
    font-size: 0.72rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.you-badge {
    font-size: 0.62rem;
    line-height: 1;
    font-weight: 700;
    color: var(--color-primary);
    border: 1px solid color-mix(in srgb, var(--color-primary) 50%, white 50%);
    border-radius: 999px;
    padding: 3px 6px;
    background: color-mix(in srgb, var(--color-primary) 10%, white 90%);
}

.comments-error {
    color: var(--color-error);
}

@media (max-width: 560px) {
    .emoji-picker {
        grid-template-columns: repeat(4, minmax(0, 1fr));
    }
}
</style>
