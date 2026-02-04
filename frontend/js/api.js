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

	let response;
	try {
		response = await fetch(BASE_URL + path, options);
	} catch (err) {
		console.error("Network error while calling API:", err);
		alert("Gagal terhubung ke server. Pastikan backend berjalan di " + BASE_URL);
		throw err;
	}

	if (response.status === 401) {
		logout();
		throw new Error("Unauthorized");
	}

	let data;
	try {
		data = await response.json();
	} catch (err) {
		console.error("Failed to parse JSON response:", err);
		alert("Response server tidak valid");
		throw err;
	}

	if (!response.ok) {
		alert(data.message || "Terjadi error");
		throw data;
	}

	return data;
}
