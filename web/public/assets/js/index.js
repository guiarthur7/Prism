fetch(API_URL + '/api/stats')
	.then(r => r.json())
	.then(data => {
		document.getElementById('nb-user').textContent = data.nbUser;
		document.getElementById('nb-post').textContent = data.nbPost;
		document.getElementById('nb-like').textContent = data.nbLike;
	});
