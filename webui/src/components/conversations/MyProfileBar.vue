<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import axios from '../../services/axios.js'
import router from '../../router/index.js'

const props = defineProps({
    profile: { type: Object, default: null }
})
const emit = defineEmits(['profile-updated'])
const localProfile = ref({
    id: Number(sessionStorage.getItem('token') || 0),
    username: 'Utente',
    photoProfile: null
})

const profileName = computed(() => {
    const username = String(localProfile.value.username || '').trim()
    return username || 'Utente'
})

const profileInitial = computed(() => profileName.value.charAt(0).toUpperCase())
const shownAvatar = computed(() => photoPreviewUrl.value || localProfile.value.photoProfile?.image || '')

const editingName = ref(false)
const newUsername = ref('')
const nameSaving = ref(false)
const nameError = ref('')

const changingPhoto = ref(false)
const photoInputRef = ref(null)
const photoFile = ref(null)
const photoPreviewUrl = ref('')
const photoSaving = ref(false)
const photoError = ref('')

watch(
    () => props.profile,
    (value) => {
        const fallbackId = value?.id ?? sessionStorage.getItem('token')
        localProfile.value = {
            id: Number(fallbackId || 0),
            username: String(value?.username || 'Utente'),
            photoProfile: value?.photoProfile || null
        }
        if (!editingName.value) {
            newUsername.value = String(localProfile.value.username || '')
        }
    },
    { immediate: true, deep: true }
)

function openPhotoPicker() {
    photoInputRef.value?.click()
}

function clearPhotoSelection() {
    if (photoPreviewUrl.value) {
        URL.revokeObjectURL(photoPreviewUrl.value)
    }
    photoPreviewUrl.value = ''
    photoFile.value = null
    if (photoInputRef.value) {
        photoInputRef.value.value = ''
    }
}

onBeforeUnmount(() => {
    clearPhotoSelection()
})

function normalizeProfileData(raw) {
    const fallbackId = raw?.id ?? localProfile.value.id ?? sessionStorage.getItem('token')
    return {
        id: Number(fallbackId || 0),
        username: String(raw?.username || localProfile.value.username || 'Utente'),
        photoProfile: raw?.photoProfile || localProfile.value.photoProfile || null
    }
}

function applyProfileUpdate(raw) {
    const updated = normalizeProfileData(raw)
    localProfile.value = { ...updated }
    sessionStorage.setItem('username', updated.username)
    sessionStorage.setItem('photoProfile', updated.photoProfile?.image || '')
    localStorage.setItem('relay-chat:profile-updated', JSON.stringify({
        userId: updated.id,
        username: updated.username,
        at: Date.now()
    }))
    emit('profile-updated', updated)
}

function toggleNameEdit() {
    editingName.value = !editingName.value
    nameError.value = ''
    if (editingName.value) {
        newUsername.value = profileName.value
        changingPhoto.value = false
        photoError.value = ''
        clearPhotoSelection()
    }
}

function togglePhotoEdit() {
    changingPhoto.value = !changingPhoto.value
    photoError.value = ''
    if (changingPhoto.value) {
        editingName.value = false
        nameError.value = ''
    } else {
        clearPhotoSelection()
    }
}

function onPhotoSelected(event) {
    const file = event?.target?.files?.[0] || null
    clearPhotoSelection()
    if (!file) return
    if (!String(file.type || '').startsWith('image/')) {
        photoError.value = 'Seleziona un file immagine valido'
        return
    }
    photoFile.value = file
    photoPreviewUrl.value = URL.createObjectURL(file)
}

async function saveName() {
    const username = newUsername.value.trim()
    if (!username) {
        nameError.value = 'Inserisci un nome valido'
        return
    }
    if (username === profileName.value) {
        editingName.value = false
        return
    }

    try {
        nameSaving.value = true
        nameError.value = ''
        const token = sessionStorage.getItem('token')
        if (!token) {
            nameError.value = 'Sessione non valida'
            return
        }

        const res = await axios.put(
            '/me/username',
            { username },
            { headers: { Authorization: `Bearer ${token}` } }
        )

        applyProfileUpdate(res.data)
        editingName.value = false
    } catch (err) {
        const data = err.response?.data
        nameError.value = typeof data === 'string'
            ? data.trim()
            : (data?.message || 'Errore durante il cambio nome')
    } finally {
        nameSaving.value = false
    }
}

async function savePhoto() {
    if (!photoFile.value) {
        photoError.value = 'Seleziona una foto'
        return
    }

    try {
        photoSaving.value = true
        photoError.value = ''
        const token = sessionStorage.getItem('token')
        if (!token) {
            photoError.value = 'Sessione non valida'
            return
        }

        const formData = new FormData()
        formData.append('photo', photoFile.value)
        const res = await axios.put(
            '/me/profile_photo',
            formData,
            { headers: { Authorization: `Bearer ${token}` } }
        )

        applyProfileUpdate(res.data)
        changingPhoto.value = false
        clearPhotoSelection()
    } catch (err) {
        const data = err.response?.data
        photoError.value = typeof data === 'string'
            ? data.trim()
            : (data?.message || 'Errore durante il cambio foto')
    } finally {
        photoSaving.value = false
    }
}

async function logout() {
    clearPhotoSelection()
    sessionStorage.removeItem('token')
    sessionStorage.removeItem('username')
    sessionStorage.removeItem('photoProfile')
    emit('profile-updated', {
        id: 0,
        username: 'Utente',
        photoProfile: null
    })
    await router.push('/')
}
</script>

<template>
    <div class="profile-bar">
        <div class="avatar-wrap">
            <img v-if="shownAvatar" class="profile-avatar" :src="shownAvatar" :alt="profileName" />
            <div v-else class="profile-avatar profile-avatar-fallback">
                {{ profileInitial }}
            </div>
        </div>
        <div class="profile-text">
            <span class="profile-label">Profilo</span>
            <p class="profile-name" :title="profileName">{{ profileName }}</p>
        </div>
        <div class="profile-actions">
            <button type="button" class="action-btn" @click="toggleNameEdit">Cambia nome</button>
            <button type="button" class="action-btn" @click="togglePhotoEdit">Cambia foto</button>
            <button type="button" class="action-btn danger-btn" @click="logout">Logout</button>
        </div>
        <form v-if="editingName" class="edit-form" @submit.prevent="saveName">
            <input v-model="newUsername" class="edit-input" placeholder="Nuovo username" :disabled="nameSaving" />
            <button type="submit" class="save-btn" :disabled="nameSaving">
                {{ nameSaving ? 'Salvo...' : 'Salva nome' }}
            </button>
            <p v-if="nameError" class="error-text">{{ nameError }}</p>
        </form>
        <form v-if="changingPhoto" class="edit-form" @submit.prevent="savePhoto">
            <input
                ref="photoInputRef"
                type="file"
                class="hidden-file-input"
                accept="image/*"
                @change="onPhotoSelected"
            />
            <div class="file-picker-row">
                <button type="button" class="picker-btn" @click="openPhotoPicker">Scegli file</button>
                <span class="file-name" :title="photoFile?.name || 'Nessun file selezionato'">
                    {{ photoFile?.name || 'Nessun file selezionato' }}
                </span>
            </div>
            <img v-if="photoPreviewUrl" class="photo-preview" :src="photoPreviewUrl" alt="Anteprima foto profilo" />
            <button type="submit" class="save-btn" :disabled="photoSaving || !photoFile">
                {{ photoSaving ? 'Carico...' : 'Salva foto' }}
            </button>
            <p v-if="photoError" class="error-text">{{ photoError }}</p>
        </form>
    </div>
</template>

<style scoped>
.profile-bar {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    margin: 8px;
    border: 1px solid color-mix(in srgb, var(--color-border-soft) 75%, white 25%);
    border-radius: 14px;
    background: linear-gradient(135deg,
            color-mix(in srgb, var(--color-surface-page) 88%, white 12%),
            color-mix(in srgb, var(--color-surface-hover) 84%, white 16%));
    box-shadow: 0 6px 16px rgba(0, 0, 0, 0.08);
}

.avatar-wrap {
    width: 44px;
    height: 44px;
    flex-shrink: 0;
}

.profile-avatar {
    width: 100%;
    height: 100%;
    display: block;
    object-fit: cover;
    border-radius: 50%;
    border: 2px solid color-mix(in srgb, white 86%, var(--color-primary) 14%);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary) 16%, white 84%), 0 3px 8px rgba(0, 0, 0, 0.12);
}

.profile-avatar-fallback {
    display: grid;
    place-items: center;
    color: var(--color-text-on-primary);
    font-size: 1rem;
    font-weight: 800;
    background: linear-gradient(135deg,
            color-mix(in srgb, var(--color-primary) 85%, black 15%),
            color-mix(in srgb, var(--color-primary) 72%, white 28%));
}

.profile-text {
    min-width: 0;
    display: grid;
    gap: 2px;
}

.profile-label {
    font-size: 0.67rem;
    line-height: 1;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: color-mix(in srgb, var(--color-text-strong) 72%, white 28%);
}

.profile-name {
    margin: 0;
    font-size: 0.95rem;
    line-height: 1.2;
    font-weight: 800;
    letter-spacing: 0.01em;
    color: var(--color-text-strong);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.profile-actions {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 6px;
}

.action-btn,
.save-btn,
.picker-btn {
    border: 1px solid color-mix(in srgb, var(--color-border-soft) 70%, white 30%);
    border-radius: 9px;
    padding: 7px 9px;
    font-size: 0.75rem;
    font-weight: 700;
    line-height: 1;
    font-family: var(--font-family-base);
    cursor: pointer;
    color: var(--color-text-strong);
    background: color-mix(in srgb, var(--color-surface-page) 75%, white 25%);
}

.action-btn:hover,
.save-btn:hover,
.picker-btn:hover {
    background: color-mix(in srgb, var(--color-surface-hover) 82%, white 18%);
}

.danger-btn {
    color: var(--color-error);
    border-color: color-mix(in srgb, var(--color-error) 45%, var(--color-border-soft) 55%);
}

.danger-btn:hover {
    background: color-mix(in srgb, var(--color-error-bg) 78%, white 22%);
}

.edit-form {
    grid-column: 1 / -1;
    display: grid;
    gap: 6px;
}

.edit-input {
    width: 100%;
    box-sizing: border-box;
    border: 1px solid var(--color-border-soft);
    border-radius: 9px;
    padding: 8px 10px;
    font-family: var(--font-family-base);
    color: var(--color-text-strong);
    background: rgba(255, 255, 255, 0.88);
}

.hidden-file-input {
    display: none;
}

.file-picker-row {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 8px;
    align-items: center;
}

.file-name {
    min-width: 0;
    font-size: 0.75rem;
    color: color-mix(in srgb, var(--color-text-strong) 82%, white 18%);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.photo-preview {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    object-fit: cover;
    border: 1px solid var(--color-border-soft);
}

.error-text {
    margin: 0;
    font-size: 0.74rem;
    color: var(--color-error);
}
</style>
