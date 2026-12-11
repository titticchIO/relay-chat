import axios from "axios";

const instance = axios.create({
	baseURL: "/",
	timeout: 1000 * 5
});

// Allega automaticamente il token Bearer se presente in sessione
instance.interceptors.request.use((config) => {
	const token = sessionStorage.getItem("token");
	if (token && !config.headers?.Authorization) {
		config.headers = config.headers || {};
		config.headers.Authorization = `Bearer ${token}`;
	}
	return config;
});

// In caso di 401 fuori dal login, pulisce la sessione locale e torna al login
instance.interceptors.response.use(
	(response) => response,
	(error) => {
		const status = error?.response?.status;
		const url = String(error?.config?.url || "");
		if (status === 401 && !url.includes("/session/login")) {
			sessionStorage.removeItem("token");
			sessionStorage.removeItem("username");
			sessionStorage.removeItem("photoProfile");
			if (typeof window !== "undefined" && window.location.hash !== "#/") {
				window.location.hash = "#/";
			}
		}
		return Promise.reject(error);
	}
);

export default instance;
