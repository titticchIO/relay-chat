<script setup>
import { ref, onMounted, onBeforeUnmount } from "vue"
import axios from "../../services/axios.js"

const emit = defineEmits(["close", "created"])

const users = ref([]);
const selectedUsers = ref([])
const groupName = ref("")
const groupPhotoInput = ref(null)
const groupPhotoFile = ref(null)
const groupPhotoPreviewUrl = ref("")
const saving = ref(false)
const error = ref("")
const usersPollInFlight = ref(false)

const USERS_POLL_INTERVAL_MS = 1000
let usersPollTimer = null


async function getUsers() {
    try {
        const token = sessionStorage.getItem("token")
        const res = await axios.get("/users", {
            params: { _ts: Date.now() },
            headers: { Authorization: `Bearer ${token}` }
        })
        users.value = Array.isArray(res.data?.users) ? res.data.users : []
    } catch (err) {
        console.error("Error fetching users:", err)
    }
}

function stopUsersPolling() {
    if (usersPollTimer) {
        window.clearTimeout(usersPollTimer)
        usersPollTimer = null
    }
}

function scheduleUsersPolling() {
    stopUsersPolling()
    if (document.hidden) return
    usersPollTimer = window.setTimeout(pollUsers, USERS_POLL_INTERVAL_MS)
}

async function pollUsers() {
    if (document.hidden) return
    if (usersPollInFlight.value) {
        scheduleUsersPolling()
        return
    }

    usersPollInFlight.value = true
    try {
        await getUsers()
    } finally {
        usersPollInFlight.value = false
        scheduleUsersPolling()
    }
}

function handleVisibilityChange() {
    stopUsersPolling()

    if (document.hidden) {
        return
    }

    getUsers().finally(() => {
        scheduleUsersPolling()
    })
}

function handleWindowFocus() {
    handleVisibilityChange()
}

function handleStorageEvent(event) {
    if (event.key !== "relay-chat:profile-updated") {
        return
    }

    stopUsersPolling()
    getUsers().finally(() => {
        scheduleUsersPolling()
    })
}

function addSelectedUser(user) {
    const isSelected = selectedUsers.value.some((selectedUser) => selectedUser.id === user.id)
    if (isSelected) {
        selectedUsers.value = selectedUsers.value.filter((selectedUser) => selectedUser.id !== user.id)
        return
    }

    selectedUsers.value.push(user)
}

function handleGroupPhotoChange(event) {
    const file = event?.target?.files?.[0] || null
    groupPhotoFile.value = file

    if (groupPhotoPreviewUrl.value) {
        URL.revokeObjectURL(groupPhotoPreviewUrl.value)
        groupPhotoPreviewUrl.value = ""
    }

    if (file) {
        groupPhotoPreviewUrl.value = URL.createObjectURL(file)
    } else if (groupPhotoInput.value) {
        groupPhotoInput.value.value = ""
    }
}

async function uploadGroupPhoto(conversationId, token) {
    if (!groupPhotoFile.value) {
        return null
    }

    const formData = new FormData()
    formData.append("photo", groupPhotoFile.value)

    const res = await axios.put(`/me/conversations/${conversationId}/group_photo`, formData, {
        headers: { Authorization: `Bearer ${token}` }
    })

    return res.data
}

async function createConversation() {
    if (selectedUsers.value.length === 0) {
        error.value = "Seleziona almeno un utente"
        return
    }

    const isGroup = selectedUsers.value.length > 1
    const normalizedGroupName = groupName.value.trim()

    if (isGroup && !normalizedGroupName) {
        error.value = "Inserisci il nome del gruppo"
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

        const payload = {
            type: isGroup ? "group" : "private",
            userIds: selectedUsers.value.map((user) => user.id)
        }

        if (isGroup) {
            payload.groupName = normalizedGroupName
        }

        const res = await axios.post("/me/conversations", payload, {
            headers: { Authorization: `Bearer ${token}` }
        })

        let createdConversation = res.data

        if (isGroup && groupPhotoFile.value && createdConversation?.id) {
            try {
                const updatedConversation = await uploadGroupPhoto(createdConversation.id, token)
                if (updatedConversation) {
                    createdConversation = updatedConversation
                }
            } catch (uploadErr) {
                console.error("Error uploading group photo:", uploadErr)
                const data = uploadErr.response?.data
                error.value = typeof data === "string" && data.trim()
                    ? data.trim()
                    : "Conversazione creata, ma il caricamento della foto del gruppo è fallito"
                emit("created", createdConversation)
                return
            }
        }

        emit("created", createdConversation)
        emit("close")
    } catch (err) {
        const data = err.response?.data
        error.value = typeof data === "string" && data.trim()
            ? data.trim()
            : data?.error || data?.message || "Errore nella creazione della conversazione"
        console.error("Error creating conversation:", err)
    } finally {
        saving.value = false
    }
}

onMounted(() => {
    getUsers()
    scheduleUsersPolling()
    document.addEventListener("visibilitychange", handleVisibilityChange)
    window.addEventListener("focus", handleWindowFocus)
    window.addEventListener("storage", handleStorageEvent)
})

onBeforeUnmount(() => {
    stopUsersPolling()
    document.removeEventListener("visibilitychange", handleVisibilityChange)
    window.removeEventListener("focus", handleWindowFocus)
    window.removeEventListener("storage", handleStorageEvent)
    if (groupPhotoPreviewUrl.value) {
        URL.revokeObjectURL(groupPhotoPreviewUrl.value)
    }
})
</script>

<template>
    <div class="overlay" @click.self="emit('close')">
        <section class="panel">
            <header class="panel-header">
                <div>
                    <p class="eyebrow">Nuova conversazione</p>
                    <h2 class="title">Seleziona i partecipanti</h2>
                </div>
                <button class="close-button" type="button" @click="emit('close')">Chiudi</button>
            </header>

            <div class="panel-body">
                <ul class="user-list">
                    <li v-for="user in users" :key="user.id">
                        <button class="user-button"
                            :class="{ selected: selectedUsers.some((selectedUser) => selectedUser.id === user.id) }"
                            type="button" @click="addSelectedUser(user)">
                            <img v-if="user.photoProfile?.image" :src="user.photoProfile.image" :alt="user.username"
                                class="avatar" />
                            <span v-else class="avatar avatar-fallback"></span>
                            <span class="username">{{ user.username }}</span>
                        </button>
                    </li>
                </ul>
            </div>

            <div v-if="selectedUsers.length > 1" class="panel-bottom-fields">
                <div class="group-fields">
                    <label for="group-name" class="field-label">Nome gruppo</label>
                    <input v-model="groupName" type="text" id="group-name" class="group-input"
                        placeholder="Inserisci il nome del gruppo" />

                    <label for="group-photo" class="field-label photo-label">Foto gruppo</label>
                    <input ref="groupPhotoInput" id="group-photo" type="file" class="photo-input" accept="image/*"
                        @change="handleGroupPhotoChange" />

                    <div v-if="groupPhotoPreviewUrl || groupPhotoFile" class="photo-preview-row">
                        <img v-if="groupPhotoPreviewUrl" :src="groupPhotoPreviewUrl" alt="Anteprima foto gruppo"
                            class="group-photo-preview" />
                        <div class="photo-meta">
                            <span class="photo-filename">{{ groupPhotoFile?.name }}</span>
                            <button v-if="groupPhotoFile" class="remove-photo-button" type="button"
                                @click="handleGroupPhotoChange({ target: { files: [] } })">
                                Rimuovi foto
                            </button>
                        </div>
                    </div>
                </div>
            </div>

            <p v-if="error" class="error-msg">{{ error }}</p>

            <footer class="panel-footer">
                <button class="primary-button" type="button" @click="createConversation" :disabled="saving">
                    {{ saving ? "Creazione..." : "Avanti" }}
                </button>
            </footer>
        </section>
    </div>
</template>

<style scoped>
.overlay {
    position: fixed;
    inset: 0;
    z-index: 30;
    background: rgba(15, 23, 42, 0.24);
    backdrop-filter: blur(4px);
    overflow: hidden;
}

.panel {
    display: flex;
    flex-direction: column;
    width: clamp(280px, 30vw, 420px);
    height: 100vh;
    max-height: 100vh;
    padding: 16px 12px 12px;
    box-sizing: border-box;
    border-right: 1px solid var(--color-border-soft);
    background:
        linear-gradient(180deg, rgba(255, 255, 255, 0.98) 0%, rgba(247, 250, 252, 0.98) 100%),
        var(--color-surface-page);
    overflow: hidden;
    box-shadow: 18px 0 40px rgba(15, 23, 42, 0.16);
}

.panel-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 8px;
}

.eyebrow {
    margin: 0 0 4px;
    font-size: 0.68rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--color-primary);
}

.title {
    margin: 0;
    font-size: 1.1rem;
    line-height: 1.2;
    color: var(--color-text-strong);
}

.helper-text {
    margin: 0 0 16px;
    line-height: 1.5;
    color: var(--color-text-strong);
}

.panel-body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    overscroll-behavior: contain;
    -webkit-overflow-scrolling: touch;
    padding-right: 4px;
}

.close-button,
.primary-button {
    appearance: none;
    border: 0;
    border-radius: 999px;
    cursor: pointer;
    font: inherit;
}

.close-button {
    padding: 8px 12px;
    background: var(--color-surface-hover);
    color: var(--color-text-strong);
    font-size: 0.92rem;
}

.primary-button {
    padding: 8px 14px;
    background: var(--color-primary);
    color: #fff;
    font-size: 0.92rem;
}

.primary-button:disabled {
    cursor: not-allowed;
    opacity: 0.65;
}

.selected-box {
    margin-bottom: 14px;
    padding: 12px;
    border: 1px solid var(--color-border-soft);
    border-radius: 16px;
    background: rgba(255, 255, 255, 0.75);
}

.selected-label {
    display: block;
    margin-bottom: 10px;
    font-size: 0.85rem;
    font-weight: 600;
    color: var(--color-text-strong);
}

.selected-users {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.selected-chip {
    padding: 6px 10px;
    border-radius: 999px;
    background: rgba(37, 99, 235, 0.12);
    color: var(--color-primary);
    font-size: 0.9rem;
    font-weight: 600;
}

.user-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: 4px;
}

.user-button {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border: 1px solid transparent;
    background: rgba(255, 255, 255, 0.82);
    text-align: left;
    cursor: pointer;
    border-radius: 12px;
    transition: transform 0.18s ease, background-color 0.18s ease, border-color 0.18s ease;
}

.user-button:hover {
    background: var(--color-surface-hover);
    transform: translateY(-1px);
}

.user-button:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
}

.user-button.selected {
    border-color: rgba(37, 99, 235, 0.35);
    background: rgba(37, 99, 235, 0.12);
}

.avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
}

.avatar-fallback {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: linear-gradient(135deg, #dbeafe 0%, #bfdbfe 100%);
    display: inline-block;
}

.username {
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--color-text-strong);
}

.panel-bottom-fields {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--color-border-soft);
    background: linear-gradient(180deg, rgba(247, 250, 252, 0.9) 0%, rgba(247, 250, 252, 1) 100%);
}

.group-fields {
    margin-top: 0;
}

.field-label {
    display: block;
    margin-bottom: 6px;
    font-size: 0.9rem;
    font-weight: 600;
    color: var(--color-text-strong);
}

.group-input {
    width: 100%;
    padding: 9px 12px;
    box-sizing: border-box;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.92);
    font: inherit;
}

.group-input:focus-visible {
    outline: 2px solid rgba(37, 99, 235, 0.28);
    outline-offset: 1px;
}

.photo-label {
    margin-top: 10px;
}

.photo-input {
    width: 100%;
    padding: 6px 0;
    color: var(--color-text-strong);
    font: inherit;
    font-size: 0.92rem;
}

.photo-preview-row {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
    padding: 8px 10px;
    border: 1px solid var(--color-border-soft);
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.72);
}

.group-photo-preview {
    width: 42px;
    height: 42px;
    border-radius: 10px;
    object-fit: cover;
    flex-shrink: 0;
}

.photo-meta {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
}

.photo-filename {
    color: var(--color-text-strong);
    font-weight: 600;
    font-size: 0.88rem;
    word-break: break-word;
}

.remove-photo-button {
    width: fit-content;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--color-primary);
    cursor: pointer;
    font: inherit;
    font-size: 0.88rem;
    font-weight: 600;
}

.error-msg {
    margin: 10px 0 0;
    padding: 0 2px;
    font-size: 0.9rem;
    color: #b42318;
}

.panel-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--color-border-soft);
    background: linear-gradient(180deg, rgba(247, 250, 252, 0.92) 0%, rgba(247, 250, 252, 1) 100%);
}
</style>
