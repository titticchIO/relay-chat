<script setup>
import { ref, onMounted, onUnmounted, watch } from "vue"
import axios from "../services/axios.js"
import ConversationList from "../components/conversations/ConversationList.vue"
import ConversationPanel from "../components/conversations/ConversationPanel.vue"

const conversations = ref([])
const loadingList = ref(false)
const selectedConv = ref()
const selectedConversationId = ref(null)
const error = ref("")

const profile = ref({
    id: Number(sessionStorage.getItem("token") || 0),
    username: sessionStorage.getItem("username") || "",
    photoProfile: sessionStorage.getItem("photoProfile")
        ? { image: sessionStorage.getItem("photoProfile") }
        : null
})

const CONVERSATIONS_POLL_INTERVAL_MS = 2000
const CONVERSATION_POLL_INTERVAL_MS = 1500

let conversationsPollTimer = null
const conversationsPollInFlight = ref(false)

function extractErrorMessage(err, fallback) {
    const data = err?.response?.data
    if (typeof data === "string" && data.trim()) return data.trim()
    return data?.error || data?.message || fallback
}

async function fetchConversations({ showLoading = true } = {}) {
    if (showLoading) loadingList.value = true
    error.value = ""
    try {
        const token = sessionStorage.getItem("token")
        const res = await axios.get("/me/conversations", {
            headers: {
                Authorization: `Bearer ${token}`
            }
        })
        conversations.value = res.data.conversationsPreview

    }
    catch (err) {
        error.value = extractErrorMessage(err, "Errore nel caricamento delle conversazioni")
        console.error("Error fetching conversations:", err)
    }
    finally {
        if (showLoading) loadingList.value = false
    }
}

function stopConversationsPolling() {
    if (conversationsPollTimer) {
        window.clearTimeout(conversationsPollTimer)
        conversationsPollTimer = null
    }
}

function scheduleConversationsPolling() {
    stopConversationsPolling()
    if (document.hidden) return
    conversationsPollTimer = window.setTimeout(pollConversations, CONVERSATIONS_POLL_INTERVAL_MS)
}

async function pollConversations() {
    if (document.hidden) return
    if (conversationsPollInFlight.value) {
        scheduleConversationsPolling()
        return
    }

    conversationsPollInFlight.value = true
    try {
        await fetchConversations({ showLoading: false })
    } finally {
        conversationsPollInFlight.value = false
        scheduleConversationsPolling()
    }
}

let conversationPollTimer = null
const conversationPollInFlight = ref(false)

async function fetchConversation(conversationId, { showLoading = true } = {}) {
    if (!conversationId) return

    if (showLoading) loadingList.value = true
    error.value = ""
    try {
        const token = sessionStorage.getItem("token")
        const res = await axios.get(`/me/conversations/${conversationId}/messages`, {
            headers: {
                Authorization: `Bearer ${token}`
            }
        })
        if (selectedConversationId.value === conversationId) {
            selectedConv.value = res.data
        }
    }
    catch (err) {
        error.value = extractErrorMessage(err, "Errore nel caricamento della conversazione")
        console.error("Error fetching conversation:", err)
    }
    finally {
        if (showLoading) loadingList.value = false
    }
}

async function getConversation(conversationId) {
    stopConversationPolling()
    selectedConversationId.value = conversationId
    await fetchConversation(conversationId, { showLoading: true })
}

function stopConversationPolling() {
    if (conversationPollTimer) {
        window.clearTimeout(conversationPollTimer)
        conversationPollTimer = null
    }
}

function scheduleConversationPolling() {
    stopConversationPolling()
    // Non esegue polling a tab nascosta per evitare false conferme di lettura
    if (document.hidden || !selectedConversationId.value) return
    conversationPollTimer = window.setTimeout(pollConversation, CONVERSATION_POLL_INTERVAL_MS)
}

async function pollConversation() {
    const conversationId = selectedConversationId.value
    if (!conversationId || document.hidden) return

    if (conversationPollInFlight.value) {
        scheduleConversationPolling()
        return
    }

    conversationPollInFlight.value = true
    try {
        await fetchConversation(conversationId, { showLoading: false })
    } finally {
        conversationPollInFlight.value = false
        if (selectedConversationId.value === conversationId) {
            scheduleConversationPolling()
        }
    }
}

watch(selectedConversationId, (conversationId) => {
    stopConversationPolling()
    if (conversationId) {
        scheduleConversationPolling()
    }
})

async function refreshActiveData() {
    const tasks = [fetchConversations({ showLoading: false })]
    if (selectedConversationId.value) {
        tasks.push(fetchConversation(selectedConversationId.value, { showLoading: false }))
    }
    await Promise.all(tasks)
}

function handleVisibilityChange() {
    stopConversationsPolling()
    stopConversationPolling()

    if (document.hidden) {
        return
    }

    refreshActiveData().finally(() => {
        scheduleConversationsPolling()
        if (selectedConversationId.value) {
            scheduleConversationPolling()
        }
    })
}

function handleWindowFocus() {
    handleVisibilityChange()
}

onMounted(async () => {
    await fetchConversations()
    scheduleConversationsPolling()
    document.addEventListener("visibilitychange", handleVisibilityChange)
    window.addEventListener("focus", handleWindowFocus)
})

onUnmounted(() => {
    stopConversationPolling()
    stopConversationsPolling()
    document.removeEventListener("visibilitychange", handleVisibilityChange)
    window.removeEventListener("focus", handleWindowFocus)
})

async function sendMessage(payload) {
    const conversationId = payload?.conversationId
    const text = payload?.message?.trim()
    const photo = payload?.photo ?? null
    const replyTo = payload?.replyTo ?? null
    const replyMessage = payload?.replyMessage ?? null
    if (!conversationId || (!text && !photo)) return

    try {
        const token = sessionStorage.getItem("token")
        const formData = new FormData()
        if (text) {
            formData.append("message", text)
        }
        if (photo) {
            formData.append("photo", photo)
        }
        const endpoint = replyTo
            ? `/me/messages/${replyTo}/reply`
            : `/me/conversations/${conversationId}/messages`
        const res = await axios.post(endpoint, formData, {
            headers: {
                Authorization: `Bearer ${token}`
            }
        })

        const normalizedMessage = { ...res.data }
        if (replyTo && replyMessage) {
            const currentReply = normalizedMessage.reply || {}
            normalizedMessage.reply = {
                id: currentReply.id ?? replyTo,
                message: currentReply.message || replyMessage.message,
                media: currentReply.media?.length ? currentReply.media : replyMessage.media,
                sender: currentReply.sender || replyMessage.sender
            }
        }

        if (selectedConv.value?.id === conversationId) {
            if (!Array.isArray(selectedConv.value.messages)) {
                selectedConv.value.messages = []
            }
            selectedConv.value.messages.push(normalizedMessage)
        }
        const preview = conversations.value.find((c) => c.id === conversationId)
        if (preview) {
            const mapped = mapPreviewFromMessage(normalizedMessage)
            preview.lastMessage = mapped.lastMessage
            preview.lastSender = mapped.lastSender
            preview.timestamp = mapped.timestamp
        }
    }
    catch (err) {
        error.value = extractErrorMessage(err, "Errore durante l'invio del messaggio")
        console.error("Error sending message:", err)
    }
}

function mapPreviewFromMessage(message) {
    if (!message) {
        return {
            lastMessage: "",
            lastSender: "",
            timestamp: ""
        }
    }
    const hasMedia = Array.isArray(message.media) && message.media.length > 0
    const text = String(message.message || "").trim()
    return {
        lastMessage: hasMedia ? (text ? `📷 ${text}` : "📷 Foto") : text,
        lastSender: message.sender?.username || "",
        timestamp: message.timestamp || ""
    }
}

async function deleteMessage(payload) {
    const conversationId = payload?.conversationId
    const messageId = payload?.messageId || payload?.message?.id
    if (!conversationId || !messageId) return

    try {
        const token = sessionStorage.getItem("token")
        if (!token) return

        await axios.delete(`/me/messages/${messageId}`, {
            headers: { Authorization: `Bearer ${token}` }
        })

        if (selectedConv.value?.id === conversationId && Array.isArray(selectedConv.value.messages)) {
            selectedConv.value.messages = selectedConv.value.messages.filter((m) => m.id !== messageId)
            const preview = conversations.value.find((c) => c.id === conversationId)
            if (preview) {
                const lastMessage = selectedConv.value.messages[selectedConv.value.messages.length - 1] || null
                const mapped = mapPreviewFromMessage(lastMessage)
                preview.lastMessage = mapped.lastMessage
                preview.lastSender = mapped.lastSender
                preview.timestamp = mapped.timestamp
            }
        }
    }
    catch (err) {
        error.value = extractErrorMessage(err, "Errore durante l'eliminazione del messaggio")
        console.error("Error deleting message:", err)
    }
}

function handleGroupRenamed(payload) {
    const conversationId = payload?.conversationId
    const groupName = payload?.groupName?.trim()
    if (!conversationId || !groupName) return

    if (selectedConv.value?.id === conversationId) {
        selectedConv.value.groupName = groupName
    }

    const preview = conversations.value.find((c) => c.id === conversationId)
    if (preview) {
        preview.name = groupName
        preview.groupName = groupName
    }
}

function handleMembersAdded(payload) {
    const conversationId = payload?.conversationId
    const members = payload?.members
    if (!conversationId || !Array.isArray(members)) return

    if (selectedConv.value?.id === conversationId) {
        selectedConv.value.members = members
        selectedConv.value.participants = members
    }
}

function handleGroupPhotoUpdated(payload) {
    const conversationId = payload?.conversationId
    if (!conversationId) return

    const groupPhoto = payload?.groupPhoto || null
    if (selectedConv.value?.id === conversationId) {
        selectedConv.value.groupPhoto = groupPhoto
    }

    const preview = conversations.value.find((c) => c.id === conversationId)
    if (preview) {
        preview.conversationPhoto = groupPhoto
    }
}

function handleGroupLeft(payload) {
    const conversationId = payload?.conversationId
    if (!conversationId) return

    conversations.value = conversations.value.filter((c) => c.id !== conversationId)
    if (selectedConv.value?.id === conversationId) {
        selectedConv.value = null
        selectedConversationId.value = null
    }
}

function handleProfileUpdated(updatedProfile) {
    if (!updatedProfile || typeof updatedProfile !== 'object') return
    profile.value = {
        ...profile.value,
        ...updatedProfile
    }
    sessionStorage.setItem('username', profile.value.username || '')
    sessionStorage.setItem('photoProfile', profile.value.photoProfile?.image || '')
}

async function handleConversationCreated(createdConversation) {
    await fetchConversations()

    if (createdConversation?.id) {
        await getConversation(createdConversation.id)
    }
}
</script>

<template>
    <div class="layout">
        <ConversationList :items="conversations" :loading="loadingList" :profile="profile" @select="getConversation"
            @profile-updated="handleProfileUpdated" @conversation-created="handleConversationCreated" />
        <ConversationPanel :conversation="selectedConv" :loading="loadingList" @send-message="sendMessage"
            @delete-message="deleteMessage" @group-renamed="handleGroupRenamed" @members-added="handleMembersAdded"
            @group-photo-updated="handleGroupPhotoUpdated" @group-left="handleGroupLeft" />
    </div>
</template>

<style scoped>
.layout {
    display: flex;
    min-height: 100vh;
}
</style>
