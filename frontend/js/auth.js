function isAuthenticated() {
	return !!localStorage.getItem("token");
}

function authGuard() {
	if (!isAuthenticated()) {
		window.location.href = "login.html";
	}
}

function logout() {
	localStorage.removeItem("token");
	window.location.href = "login.html";
}

async function login(email, password) {
	const res = await apiFetch("/api/login", {
		method: "POST",
		body: JSON.stringify({ email, password }),
	});

	localStorage.setItem("token", res.data.token);
	window.location.href = "index.html";
}

async function register(username, email, password) {
	await apiFetch("/api/register", {
		method: "POST",
		body: JSON.stringify({ username, email, password }),
	});

	alert("Register berhasil, silakan login");
	window.location.href = "login.html";
}
