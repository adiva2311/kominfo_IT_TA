function getToken() {
	return localStorage.getItem("token");
}

async function apiFetch(path, options = {}) {
	const token = getToken();

	options.headers = {
		"Content-Type": "application/json",
		...(token && { Authorization: "Bearer " + token }),
		...options.headers,
	};

	const response = await fetch(BASE_URL + path, options);

	if (response.status === 401) {
		logout();
		throw new Error("Unauthorized");
	}

	const data = await response.json();

	if (!response.ok) {
		alert(data.message || "Terjadi error");
		throw data;
	}

	return data;
}
