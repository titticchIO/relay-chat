<script setup>
import ConversationPreviewItem from './ConversationPreviewItem.vue';
import MyProfileBar from './MyProfileBar.vue';

const props = defineProps({
    items: { type: Array, default: () => [] },
    loading: { type: Boolean, default: false },
    profile: { type: Object, default: null }
})

const emit = defineEmits(["select", "profile-updated"])
</script>

<template>
    <div>
        <aside class="barralaterale">
            <MyProfileBar :profile="props.profile" @profile-updated="emit('profile-updated', $event)" />
            <ul>
                <li v-for="c in props.items" :key=c.id class="conv">
                    <ConversationPreviewItem :conversation="c" @select="emit('select', $event)" />
                </li>
            </ul>
        </aside>
    </div>
</template>

<style>
.barralaterale {
    /* width: 100px; */
    width: clamp(280px, 30vw, 420px);
    flex: 0 0 clamp(280px, 30vw, 420px);
    height: 100vh;
    overflow-y: auto;
    border-right: 1px solid var(--color-border-soft);
    background: var(--color-surface-page);
}

ul {
    list-style: none;
    margin: 0;
    padding: 0 5px;
}

.convbutton:hover {
    background: var(--color-surface-hover);
}

.convbutton:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: -2px;
}
</style>
