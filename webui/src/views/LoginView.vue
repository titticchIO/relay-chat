<script setup>
import { ref } from "vue";
import axios from "../services/axios.js";
import router from "../router/index.js";
const username = ref("");
const token = ref("");
const loginError = ref("");
async function doLogin() {
    loginError.value = "";
    try {
        const res = await axios.post("/session/login", {
            username: username.value,
        });
        token.value = res.data.token;
        sessionStorage.setItem("token", token.value);
        sessionStorage.setItem("username", res.data.username || username.value)
        sessionStorage.setItem("photoProfile", res.data.photoProfile?.image || "")
        await router.push("/me/conversations")
    } catch (err) {
        const data = err.response?.data;
        loginError.value =
            typeof data === "string"
                ? data.trim()
                : data?.message || data?.error || "Server non raggiungibile";
    }
}
</script>

<template>
    <div class="contenitore">
        <form class="login-form" @submit.prevent="doLogin">
            <h2 id="t1">Inserisci il tuo username:</h2>
            <input id="input" type="text" v-model="username" />
            <button id="b1" type="submit">Fai login</button>
            <p v-if="loginError" class="login-error">{{ loginError }}</p>
        </form>
    </div>
</template>

<style scoped>
.login-form {
    display: flex;
    justify-content: center;
    align-items: center;
    flex-direction: column;
    gap: 15px;
}

.contenitore {
    min-height: 100vh;
    display: flex;
    justify-content: center;
    align-items: center;
    flex-direction: column;
    gap: 15px;
    background-color: var(--color-surface-page);
    font-family: var(--font-family-base);
}

#t1 {
    color: var(--color-accent);
    font-size: 2rem;
}

#input {
    padding: 10px;
    border: 2px solid var(--color-border-soft);
    border-radius: 10px;
    font-family: var(--font-family-base);
}

#b1 {
    padding: 12px 24px;
    cursor: pointer;
    border-radius: 10px;
    background-color: var(--color-primary);
    color: var(--color-text-on-primary);
    border: none;
    font-weight: bold;
    transition: background-color 0.3s;
    font-family: var(--font-family-base);
}

#b1:hover {
    background-color: var(--color-primary-hover);
}

h2 {
    margin: 0;
}

.login-error {
    margin: 0;
    padding: 10px 14px;
    border-radius: 10px;
    border: 1px solid var(--color-error-border);
    background-color: var(--color-error-bg);
    color: var(--color-error);
    font-weight: 700;
    font-size: 0.95rem;
}
</style>
