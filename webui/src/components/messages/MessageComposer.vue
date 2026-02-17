<script setup>
import { computed, onBeforeUnmount, ref, watch } from "vue";

const props = defineProps({
    conversation: { type: Object, required: true },
    replyTo: { type: Object, default: null }
});

const emit = defineEmits(["send-message", "cancel-reply"]);
const message = ref("");
const photoInput = ref(null);
const selectedPhoto = ref(null);
const photoPreviewUrl = ref("");

const canSend = computed(() => {
    return message.value.trim().length > 0 || Boolean(selectedPhoto.value);
});
const replyPreviewText = computed(() => {
    const reply = props.replyTo;
    if (!reply) return "";
    if (reply.message) {
        return reply.media?.length ? `📷 ${reply.message}` : reply.message;
    }
    if (reply.media?.length) return "📷 Media allegata";
    return "Messaggio non disponibile";
});

watch(selectedPhoto, (file) => {
    if (photoPreviewUrl.value) {
        URL.revokeObjectURL(photoPreviewUrl.value);
        photoPreviewUrl.value = "";
    }
    if (file) {
        photoPreviewUrl.value = URL.createObjectURL(file);
    }
});

onBeforeUnmount(() => {
    if (photoPreviewUrl.value) {
        URL.revokeObjectURL(photoPreviewUrl.value);
    }
});

function onPhotoChange(event) {
    const file = event.target.files?.[0] ?? null;
    selectedPhoto.value = file;
}

function clearPhoto() {
    selectedPhoto.value = null;
    if (photoInput.value) {
        photoInput.value.value = "";
    }
}

function sendMessage() {
    const text = message.value.trim();
    if (!text && !selectedPhoto.value) return;

    emit("send-message", {
        message: text,
        photo: selectedPhoto.value,
        replyTo: props.replyTo?.id ?? null
    });
    message.value = "";
    clearPhoto();
}
</script>

<template>
    <form class="composer" @submit.prevent="sendMessage">
        <div v-if="props.replyTo" class="reply-target">
            <p class="reply-title">
                Risposta a {{ props.replyTo?.sender?.username || `messaggio #${props.replyTo?.id}` }}
            </p>
            <p class="reply-body">{{ replyPreviewText }}</p>
            <button type="button" class="reply-cancel" @click="emit('cancel-reply')">Annulla</button>
        </div>

        <div v-if="photoPreviewUrl" class="photo-preview">
            <img
                class="preview-thumb"
                :src="photoPreviewUrl"
                alt="Anteprima immagine"
                title="Rimuovi immagine"
                @click="clearPhoto"
            />
        </div>

        <div class="composer-main">
            <label class="attach-button" aria-label="Allega immagine" title="Allega immagine">
                <input ref="photoInput" type="file" accept="image/*" class="hidden-input" @change="onPhotoChange" />
                <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path
                        d="M21.44 11.05l-8.49 8.49a5.5 5.5 0 0 1-7.78-7.78l9.19-9.19a3.5 3.5 0 1 1 4.95 4.95l-9.19 9.19a1.5 1.5 0 0 1-2.12-2.12l8.48-8.49"
                        fill="none"
                        stroke="currentColor"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="1.8"
                    />
                </svg>
            </label>
            <input v-model="message" placeholder="Scrivi un messaggio" type="text" />
            <button
                type="submit"
                class="send-button"
                :disabled="!canSend"
                aria-label="Invia messaggio"
                title="Invia messaggio"
            >
                <svg viewBox="0 0 20 20" aria-hidden="true">
                    <path
                        d="M3.108 2.058a.75.75 0 0 1 .85-.14l15 7a.75.75 0 0 1 0 1.364l-15 7A.75.75 0 0 1 2 16.602V12.5a.75.75 0 0 1 .59-.73L9.5 10 2.59 8.23A.75.75 0 0 1 2 7.5V3.398a.75.75 0 0 1 1.108-.64Z" />
                </svg>
            </button>
        </div>
    </form>
</template>

<style scoped>
.composer {
    display: flex;
    flex-direction: column;
    gap: 8px;
}

.reply-target {
    border-left: 3px solid var(--color-primary);
    border-radius: 8px;
    padding: 6px 8px;
    background: rgba(255, 255, 255, 0.7);
}

.reply-title {
    margin: 0;
    font-size: 0.72rem;
    font-weight: 700;
    color: var(--color-text-strong);
}

.reply-body {
    margin: 2px 0 0;
    font-size: 0.72rem;
    color: var(--color-text-strong);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.reply-cancel {
    margin-top: 4px;
    border: 0;
    background: transparent;
    color: var(--color-text-strong);
    font-size: 0.7rem;
    padding: 0;
    cursor: pointer;
    text-decoration: underline;
}

.composer-main {
    display: flex;
    gap: 10px;
    align-items: center;
}

.hidden-input {
    display: none;
}

.attach-button {
    width: 42px;
    height: 42px;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    padding: 0;
    line-height: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    color: var(--color-text-strong);
    flex-shrink: 0;
}

.attach-button svg {
    width: 20px;
    height: 20px;
    display: block;
}

.composer-main input {
    flex: 1;
    min-width: 0;
    border: 1px solid var(--color-border-soft);
    border-radius: 10px;
    padding: 10px 12px;
    font-family: var(--font-family-base);
}

.send-button {
    border: 0;
    border-radius: 10px;
    width: 42px;
    height: 42px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    background: var(--color-primary);
    color: var(--color-text-on-primary);
    cursor: pointer;
}

.send-button svg {
    width: 18px;
    height: 18px;
    display: block;
    fill: currentColor;
}

.send-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}

.photo-preview {
    display: block;
    max-width: min(100%, 180px);
}

.preview-thumb {
    display: block;
    width: 100%;
    max-height: 120px;
    border-radius: 8px;
    object-fit: contain;
    border: 1px solid var(--color-border-soft);
    cursor: pointer;
}
</style>
