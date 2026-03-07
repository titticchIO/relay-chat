import axios from "axios";

function getBaseURL() {
	const configuredApiUrl = new URL(__API_URL__);

	if (typeof window === "undefined") {
		return configuredApiUrl.toString();
	}

	const isEmbeddedDashboard =
		window.location.pathname === "/dashboard" ||
		window.location.pathname.startsWith("/dashboard/");

	if (!isEmbeddedDashboard) {
		return configuredApiUrl.toString();
	}

	return new URL(configuredApiUrl.pathname, window.location.origin).toString();
}

const instance = axios.create({
	baseURL: getBaseURL(),
	timeout: 1000 * 5
});

export default instance;
