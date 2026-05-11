const params = new URLSearchParams(window.location.search);
const token = params.get('token');
const error = params.get('error');
const success = params.get('success') === 'true';

document.getElementById('reset-form').action = API_URL + '/reset-password';
document.getElementById('token-input').value = token || '';

if (success) {
	document.getElementById('msg-success').style.display = 'block';
	document.getElementById('link-login').style.display = 'block';
	document.getElementById('form-section').style.display = 'none';
} else if (!token) {
	document.getElementById('msg-invalid').style.display = 'block';
	document.getElementById('link-forgot').style.display = 'block';
	document.getElementById('form-section').style.display = 'none';
} else if (error) {
	const errors = {
		match: 'Les mots de passe ne correspondent pas.',
		weak: 'Mot de passe trop faible. Respectez les règles ci-dessous.',
		invalid: 'Lien invalide ou introuvable.',
		used: 'Ce lien a déjà été utilisé.',
		expired: 'Ce lien a expiré. Veuillez refaire une demande.',
		server: 'Erreur interne, veuillez réessayer.'
	};
	const el = document.getElementById('msg-error');
	el.textContent = errors[error] || 'Erreur interne, veuillez réessayer.';
	el.style.display = 'block';
}
