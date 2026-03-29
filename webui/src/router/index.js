import {createRouter, createWebHashHistory} from 'vue-router'
// import HomeView from '../views/HomeView.vue'
import LoginView from "../views/LoginView.vue"
import ConversationsView from '../views/ConversationsView.vue'

const router = createRouter({
	history: createWebHashHistory(import.meta.env.BASE_URL),
	routes: [
		{path: '/', component: LoginView},
		{path:"/me/conversations", component: ConversationsView}
		// {path: '/link1', component: HomeView},
		// {path: '/link2', component: HomeView},
		// {path: '/some/:id/link', component: HomeView},
	]
})

router.beforeEach((to) => {
	const token = sessionStorage.getItem("token")
	const isAuthenticated = Boolean(token && token.trim())

	if (to.path === "/me/conversations" && !isAuthenticated) {
		return "/"
	}

	if (to.path === "/" && isAuthenticated) {
		return "/me/conversations"
	}
})

export default router
