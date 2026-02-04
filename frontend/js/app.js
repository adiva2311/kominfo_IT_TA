async function getDataList() {
	try {
		const res = await apiFetch("/api/data");
		return res.data || [];
	} catch (error) {
		console.error("Error fetching data:", error);
		return [];
	}
}

async function createData() {
	const name = document.getElementById("name").value;
	const address = document.getElementById("address").value;
	const ktp = document.getElementById("ktp").value;
	const phone = document.getElementById("phone").value;

	if (!name.trim() || !address.trim() || !ktp.trim() || !phone.trim()) {
		alert("Semua field harus diisi");
		return;
	}

	try {
		await apiFetch("/api/data", {
			method: "POST",
			body: JSON.stringify({ name, address, ktp, phone }),
		});

		document.getElementById("name").value = "";
		document.getElementById("address").value = "";
		document.getElementById("ktp").value = "";
		document.getElementById("phone").value = "";
		renderDataList();
	} catch (error) {
		console.error("Error creating data:", error);
	}
}

async function deleteData(id) {
	if (!confirm("Apakah Anda yakin ingin menghapus data ini?")) {
		return;
	}

	try {
		await apiFetch(`/api/data/${id}`, {
			method: "DELETE",
		});

		renderDataList();
	} catch (error) {
		console.error("Error deleting data:", error);
	}
}

async function updateData(id) {
	const dataList = await getDataList();
	const data = dataList.find((d) => d.id === id);

	if (!data) {
		alert("Data tidak ditemukan");
		return;
	}

	const name = prompt("Edit Nama:", data.name);
	if (name === null) return;

	const address = prompt("Edit Alamat:", data.address);
	if (address === null) return;

	const ktp = prompt("Edit No. KTP:", data.ktp);
	if (ktp === null) return;

	const phone = prompt("Edit No. Telepon:", data.phone);
	if (phone === null) return;

	if (!name.trim() || !address.trim() || !ktp.trim() || !phone.trim()) {
		alert("Semua field harus diisi");
		return;
	}

	try {
		await apiFetch(`/api/data/${id}`, {
			method: "PUT",
			body: JSON.stringify({ name, address, ktp, phone }),
		});

		renderDataList();
	} catch (error) {
		console.error("Error updating data:", error);
	}
}

async function renderDataList() {
	const dataList = await getDataList();
	const tbody = document.getElementById("data-list");
	tbody.innerHTML = "";

	if (dataList.length === 0) {
		tbody.innerHTML = "<tr><td colspan='6' style='text-align: center; padding: 20px;'>Tidak ada data</td></tr>";
		return;
	}

	dataList.forEach((data, index) => {
		const tr = document.createElement("tr");
		tr.innerHTML = `
			<td>${index + 1}</td>
			<td>${escapeHtml(data.name)}</td>
			<td>${escapeHtml(data.address)}</td>
			<td>${escapeHtml(data.ktp)}</td>
			<td>${escapeHtml(data.phone)}</td>
			<td class="action-buttons">
				<button onclick="updateData(${data.id})" class="btn-edit">Edit</button>
				<button onclick="deleteData(${data.id})" class="btn-delete">Hapus</button>
			</td>
		`;
		tbody.appendChild(tr);
	});
}

function escapeHtml(text) {
	const map = {
		"&": "&amp;",
		"<": "&lt;",
		">": "&gt;",
		'"': "&quot;",
		"'": "&#039;",
	};
	return text.replace(/[&<>"']/g, (m) => map[m]);
}

document.addEventListener("DOMContentLoaded", renderDataList);
