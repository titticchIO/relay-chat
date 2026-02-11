<script setup>
    import {ref} from "vue"
    import axios from "../services/axios.js"
    const username = ref("")
    const token = ref("")
    async function doLogin() {
        try {
            const res = await axios.post("/session/login", {username : username.value})
            token.value = res.data.token
            localStorage.setItem("token", token.value)
        } catch (err) {
            console.error("login request failed", err)
        }
    }
</script>

<template>
    <div class = "contenitore">
        <h2>Inserisci il tuo username:</h2>
        <input type = "text" v-model = "username" />
        <button @click = "doLogin">Fai login</button>
    </div>
</template>

<style>
    .contenitore {
        /* text-align: center; */
        min-height: 100vh;
        display: flex;
        justify-content: center;
        align-items: center;
        flex-direction: column;
        gap: 15px;
    }

    h2 {margin:0;}
</style>
