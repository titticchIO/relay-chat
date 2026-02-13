<script setup>
import { ref, onMounted } from "vue"
import axios from "../services/axios.js"
import ConversationList from "../components/conversations/ConversationList.vue"
import ConversationPanel from "../components/conversations/ConversationPanel.vue"

const conversations = ref([])
const loadingList = ref(false)
const selectedConv = ref()
const error = ref("")

async function fetchConversations() {
    loadingList.value = true
    error.value = ""
    try {
        const token = localStorage.getItem("token")
        const res = await axios.get("/me/conversations", {
            headers: {
                Authorization: `Bearer ${token}`
            }
        })
        conversations.value = res.data.conversationsPreview

    }
    catch (err) {

    }
    finally {
        loadingList.value = false
    }
}

async function getConversation(conversationId) {
    loadingList.value = true
    error.value = ""
    try {
        const token = localStorage.getItem("token")
        const res = await axios.get(`/me/conversations/${conversationId}/messages`, {
            headers: {
                Authorization: `Bearer ${token}`
            }
        })
        selectedConv.value = res.data
    }
    catch (err) {

    }
    finally {
        loadingList.value = false
    }
}

onMounted(fetchConversations)
</script>

<template>
    <div class="layout">
        <ConversationList :items="conversations" :loading="loadingList" @select="getConversation" />
        <ConversationPanel :conversation="selectedConv" :loading="loadingList" />
    </div>
</template>

<style scoped>
.layout {
    display: flex;
    min-height: 100vh;
}
</style>
