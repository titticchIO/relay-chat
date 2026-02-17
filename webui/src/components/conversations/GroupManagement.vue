<script setup>
import { ref } from "vue"
import axios from "../../services/axios.js"

const renaming = ref(false)
const saving = ref(false)
const error = ref("")
const newName = ref("")

const adding = ref(false)
const toBeAdded = ref("")
const addingSaving = ref(false)
const addError = ref("")

const props = defineProps({
    conversation: { type: Object, required: true }
})
const emit = defineEmits(["renamed", "members-added"])

function toggleRename() {
    renaming.value = !renaming.value
    if (renaming.value) {
        adding.value = false
        addError.value = ""
    }
}

function toggleAdding() {
    adding.value = !adding.value
    if (adding.value) {
        renaming.value = false
        error.value = ""
    } else {
        toBeAdded.value = ""
        addError.value = ""
    }
}

async function editName() {
    const conversationId = props.conversation?.id
    const groupName = newName.value.trim()
    if (!conversationId || !groupName) {
        error.value = "Inserisci un nome valido"
        return
    }

    try {
        saving.value = true
        error.value = ""
        const token = sessionStorage.getItem("token")
        if (!token) {
            error.value = "Sessione non valida"
            return
        }
        await axios.put(`/me/conversations/${conversationId}/group_name`,
            { groupName },
            { headers: { Authorization: `Bearer ${token}` } }
        )

        emit("renamed", groupName)
        renaming.value = false
    }
    catch (err) {
        error.value = err.response?.data?.message || "Errore nel cambio nome gruppo"
    }
    finally {
        saving.value = false
    }
}

async function addToGroup() {
    const conversationId = props.conversation?.id
    const username = toBeAdded.value.trim()
    if (!conversationId) {
        addError.value = "Conversazione non valida"
        return
    }
    if (!username) {
        addError.value = "Inserisci uno username valido"
        return
    }

    try {
        addingSaving.value = true
        addError.value = ""
        const token = sessionStorage.getItem("token")
        if (!token) {
            addError.value = "Sessione non valida"
            return
        }
        const usersRes = await axios.get("/users", {
            params: { username },
            headers: { Authorization: `Bearer ${token}` }
        })

        const users = Array.isArray(usersRes.data?.users) ? usersRes.data.users : []
        const normalizedUsername = username.toLowerCase()
        const exactMatch = users.find((u) => String(u.username || "").toLowerCase() === normalizedUsername)
        const selectedUser = exactMatch || (users.length === 1 ? users[0] : null)
        if (!selectedUser?.id) {
            addError.value = users.length > 1
                ? "Username ambiguo, scrivilo esattamente"
                : "Utente non trovato"
            return
        }

        const currentMembers = props.conversation?.members || props.conversation?.participants || []
        if (currentMembers.some((m) => m.id === selectedUser.id)) {
            addError.value = "Utente già presente nel gruppo"
            return
        }

        const res = await axios.post(
            `/me/conversations/${conversationId}/members`,
            { userIds: [selectedUser.id] },
            { headers: { Authorization: `Bearer ${token}` } }
        )

        if (Array.isArray(res.data?.members)) {
            emit("members-added", res.data.members)
        }

        toBeAdded.value = ""
        adding.value = false
    }
    catch (err) {
        addError.value = err.response?.data?.message || "Errore nell'aggiunta al gruppo"
    }
    finally {
        addingSaving.value = false
    }
}
</script>

<template>
    <section class="group-popover" role="menu" aria-label="Opzioni gruppo">
        <button type="button" @click="toggleRename" class="action-btn">Cambia nome</button>
        <form v-if="renaming" class="rename-form" @submit.prevent="editName">
            <input v-model="newName" class="rename-input" placeholder="Nuovo nome gruppo" />
            <button type="submit" class="save-btn" :disabled="saving">{{ saving ? "Salvo..." : "Salva" }}</button>
            <p v-if="error" class="error-text">{{ error }}</p>
        </form>
        <button type="button" class="action-btn" @click="toggleAdding">Aggiungi al gruppo</button>
        <form v-if="adding" class="rename-form" @submit.prevent="addToGroup">
            <input
                v-model="toBeAdded"
                class="rename-input"
                placeholder="Username utente"
            />
            <button type="submit" class="save-btn" :disabled="addingSaving">
                {{ addingSaving ? "Aggiungo..." : "Aggiungi" }}
            </button>
            <p v-if="addError" class="error-text">{{ addError }}</p>
        </form>
        <button type="button" class="action-btn danger">Esci dal gruppo</button>
    </section>
</template>

<style scoped>
.group-popover {
    width: min(100%, 220px);
    background: var(--color-surface-page, #fff);
    border-radius: 10px;
    border: 1px solid var(--color-border-soft, #ddd);
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.16);
    padding: 6px;
    display: grid;
    gap: 4px;
}

.action-btn {
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--color-text-strong);
    padding: 8px 10px;
    text-align: left;
    cursor: pointer;
    font-family: var(--font-family-base);
}

.action-btn:hover {
    background: var(--color-surface-hover);
}

.action-btn.danger {
    color: #b42318;
}

.rename-form {
    display: grid;
    gap: 6px;
    padding: 4px 6px;
}

.rename-input {
    border: 1px solid var(--color-border-soft, #ddd);
    border-radius: 7px;
    padding: 8px 10px;
    font-family: var(--font-family-base);
}

.save-btn {
    border: 1px solid var(--color-border-soft, #ddd);
    border-radius: 7px;
    background: var(--color-surface-hover);
    padding: 8px 10px;
    text-align: left;
    cursor: pointer;
    font-family: var(--font-family-base);
}

.save-btn:disabled {
    cursor: not-allowed;
    opacity: 0.7;
}

.error-text {
    margin: 0;
    padding: 0 8px;
    font-size: 0.8rem;
    color: #b42318;
}
</style>
