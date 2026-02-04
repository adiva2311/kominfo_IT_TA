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
	const res = await apiFetch("/login", {
		method: "POST",
		body: JSON.stringify({ email, password }),
	});

	localStorage.setItem("token", res.token);
	window.location.href = "index.html";
}

async function register(email, password) {
	await apiFetch("/register", {
		method: "POST",
		body: JSON.stringify({ email, password }),
	});

	alert("Register berhasil, silakan login");
	window.location.href = "login.html";
}
