<script setup>
import { ref, onMounted } from "vue"
import axios from "../services/axios.js"
import ConversationList from "../components/conversations/ConversationList.vue"
const conversations = ref([])
const loadingList = ref(false)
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
}

onMounted(fetchConversations)
</script>

<template>
    <div class="layout">
        <ConversationList :items="conversations" :loading="loadingList" />

    </div>
</template>

<style></style>