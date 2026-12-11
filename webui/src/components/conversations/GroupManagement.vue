<script setup>
import { onBeforeUnmount, ref } from "vue"
import axios from "../../services/axios.js"

const renaming = ref(false)
const saving = ref(false)
const error = ref("")
const newName = ref("")

const adding = ref(false)
const toBeAdded = ref("")
const addingSaving = ref(false)
const addError = ref("")

const changingPhoto = ref(false)
const photoFileInput = ref(null)
const photoFile = ref(null)
const photoPreviewUrl = ref("")
const photoSaving = ref(false)
const photoError = ref("")

const leaving = ref(false)
const leaveError = ref("")
const confirmingLeave = ref(false)

const props = defineProps({
    conversation: { type: Object, required: true }
})
const emit = defineEmits(["renamed", "members-added", "photo-updated", "left-group"])

function extractErrorMessage(err, fallback) {
    const data = err?.response?.data
    if (typeof data === "string" && data.trim()) return data.trim()
    return data?.error || data?.message || fallback
}

function clearPhotoSelection() {
    if (photoPreviewUrl.value) {
        URL.revokeObjectURL(photoPreviewUrl.value)
    }
    photoPreviewUrl.value = ""
    photoFile.value = null
    if (photoFileInput.value) {
        photoFileInput.value.value = ""
    }
}

onBeforeUnmount(() => {
    clearPhotoSelection()
})

function toggleRename() {
    renaming.value = !renaming.value
    if (renaming.value) {
        adding.value = false
        changingPhoto.value = false
        confirmingLeave.value = false
        addError.value = ""
        photoError.value = ""
        clearPhotoSelection()
    }
    leaveError.value = ""
}

function toggleAdding() {
    adding.value = !adding.value
    if (adding.value) {
        renaming.value = false
        changingPhoto.value = false
        confirmingLeave.value = false
        error.value = ""
        photoError.value = ""
        clearPhotoSelection()
    } else {
        toBeAdded.value = ""
        addError.value = ""
    }
    leaveError.value = ""
}

function togglePhotoChange() {
    changingPhoto.value = !changingPhoto.value
    if (changingPhoto.value) {
        renaming.value = false
        adding.value = false
        confirmingLeave.value = false
        error.value = ""
        addError.value = ""
    } else {
        clearPhotoSelection()
    }
    photoError.value = ""
    leaveError.value = ""
}

function toggleLeaveConfirmation() {
    confirmingLeave.value = !confirmingLeave.value
    if (confirmingLeave.value) {
        renaming.value = false
        adding.value = false
        changingPhoto.value = false
        clearPhotoSelection()
        error.value = ""
        addError.value = ""
        photoError.value = ""
    } else {
        leaveError.value = ""
    }
}

function cancelLeave() {
    confirmingLeave.value = false
    leaveError.value = ""
}

function onPhotoSelected(event) {
    const file = event?.target?.files?.[0] || null
    clearPhotoSelection()

    if (!file) {
        return
    }

    if (!String(file.type || "").startsWith("image/")) {
        photoError.value = "Seleziona un'immagine valida"
        return
    }

    photoError.value = ""
    photoFile.value = file
    photoPreviewUrl.value = URL.createObjectURL(file)
}

function openPhotoPicker() {
    photoFileInput.value?.click()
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
        error.value = extractErrorMessage(err, "Errore nel cambio nome gruppo")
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
        addError.value = extractErrorMessage(err, "Errore nell'aggiunta al gruppo")
    }
    finally {
        addingSaving.value = false
    }
}

async function setGroupPhoto() {
    const conversationId = props.conversation?.id
    if (!conversationId) {
        photoError.value = "Conversazione non valida"
        return
    }
    if (!photoFile.value) {
        photoError.value = "Seleziona una foto"
        return
    }

    try {
        photoSaving.value = true
        photoError.value = ""
        const token = sessionStorage.getItem("token")
        if (!token) {
            photoError.value = "Sessione non valida"
            return
        }

        const formData = new FormData()
        formData.append("photo", photoFile.value)

        const res = await axios.put(
            `/me/conversations/${conversationId}/group_photo`,
            formData,
            { headers: { Authorization: `Bearer ${token}` } }
        )

        emit("photo-updated", {
            conversationId,
            groupPhoto: res.data?.groupPhoto || null
        })
        changingPhoto.value = false
        clearPhotoSelection()
    }
    catch (err) {
        photoError.value = extractErrorMessage(err, "Errore nel cambio foto gruppo")
    }
    finally {
        photoSaving.value = false
    }
}

async function leaveGroup() {
    const conversationId = props.conversation?.id
    if (!conversationId) {
        leaveError.value = "Conversazione non valida"
        return
    }

    try {
        leaving.value = true
        leaveError.value = ""
        const token = sessionStorage.getItem("token")
        if (!token) {
            leaveError.value = "Sessione non valida"
            return
        }

        await axios.delete(`/me/conversations/${conversationId}/members/me`, {
            headers: { Authorization: `Bearer ${token}` }
        })

        confirmingLeave.value = false
        emit("left-group", { conversationId })
    }
    catch (err) {
        leaveError.value = extractErrorMessage(err, "Errore durante l'uscita dal gruppo")
    }
    finally {
        leaving.value = false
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
        <button type="button" class="action-btn" @click="togglePhotoChange">Cambia foto</button>
        <form v-if="changingPhoto" class="rename-form" @submit.prevent="setGroupPhoto">
            <input
                ref="photoFileInput"
                type="file"
                class="hidden-file-input"
                accept="image/*"
                @change="onPhotoSelected"
            />
            <div class="file-picker-row">
                <button type="button" class="file-picker-btn" @click="openPhotoPicker">
                    Scegli file
                </button>
                <span
                    class="file-picker-name"
                    :title="photoFile?.name || 'Nessun file selezionato'"
                >
                    {{ photoFile?.name || "Nessun file selezionato" }}
                </span>
            </div>
            <img
                v-if="photoPreviewUrl"
                class="group-photo-preview"
                :src="photoPreviewUrl"
                alt="Anteprima foto gruppo"
            />
            <button type="submit" class="save-btn" :disabled="photoSaving || !photoFile">
                {{ photoSaving ? "Carico..." : "Salva foto" }}
            </button>
            <p v-if="photoError" class="error-text">{{ photoError }}</p>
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
        <button
            type="button"
            class="action-btn danger"
            :disabled="leaving"
            @click="toggleLeaveConfirmation"
        >
            Esci dal gruppo
        </button>
        <div v-if="confirmingLeave" class="leave-confirm-box">
            <p class="leave-confirm-text">Confermi di uscire dal gruppo?</p>
            <div class="leave-confirm-actions">
                <button type="button" class="save-btn leave-cancel-btn" :disabled="leaving" @click="cancelLeave">
                    Annulla
                </button>
                <button type="button" class="save-btn leave-confirm-btn" :disabled="leaving" @click="leaveGroup">
                    {{ leaving ? "Esco..." : "Conferma uscita" }}
                </button>
            </div>
            <p v-if="leaveError" class="error-text">{{ leaveError }}</p>
        </div>
    </section>
</template>

<style scoped>
.group-popover {
    width: min(100%, 260px);
    background: var(--color-surface-page, #fff);
    border-radius: 10px;
    border: 1px solid var(--color-border-soft, #ddd);
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.16);
    padding: 6px;
    display: grid;
    gap: 4px;
    overflow: hidden;
}

.group-popover,
.group-popover * {
    box-sizing: border-box;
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

.action-btn:disabled {
    cursor: not-allowed;
    opacity: 0.7;
}

.action-btn.danger {
    color: #b42318;
}

.rename-form {
    display: grid;
    gap: 6px;
    padding: 4px 6px;
    width: 100%;
    min-width: 0;
}

.rename-input {
    border: 1px solid var(--color-border-soft, #ddd);
    border-radius: 7px;
    padding: 8px 10px;
    font-family: var(--font-family-base);
    width: 100%;
    min-width: 0;
}

.rename-input::placeholder {
    color: var(--color-input-placeholder, #757575);
}

.save-btn {
    border: 1px solid var(--color-border-soft, #ddd);
    border-radius: 7px;
    background: var(--color-surface-hover);
    padding: 8px 10px;
    text-align: left;
    cursor: pointer;
    font-family: var(--font-family-base);
    width: 100%;
    min-width: 0;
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

.hidden-file-input {
    display: none;
}

.file-picker-row {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: center;
    gap: 8px;
    min-width: 0;
}

.file-picker-btn {
    border: 1px solid var(--color-border-soft, #ddd);
    border-radius: 7px;
    background: #fff;
    color: var(--color-input-placeholder, #757575);
    padding: 8px 10px;
    cursor: pointer;
    font-family: var(--font-family-base);
    white-space: nowrap;
}

.file-picker-btn:hover {
    background: var(--color-surface-hover);
}

.file-picker-name {
    min-width: 0;
    color: var(--color-text-strong);
    font-size: 0.88rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.group-photo-preview {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    object-fit: cover;
    border: 1px solid var(--color-border-soft, #ddd);
}

.leave-confirm-box {
    display: grid;
    gap: 6px;
    padding: 4px 6px 6px;
}

.leave-confirm-text {
    margin: 0;
    padding: 0 8px;
    font-size: 0.86rem;
    color: var(--color-text-strong);
}

.leave-confirm-actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
    padding: 0 6px;
}

.leave-confirm-actions .save-btn {
    width: 100%;
    text-align: center;
}

.leave-cancel-btn {
    color: var(--color-text-strong);
}

.leave-confirm-btn {
    color: #b42318;
}
</style>
