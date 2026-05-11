const params = new URLSearchParams(window.location.search);

if (params.get('sent') === 'true') {
	document.getElementById('msg-sent').style.display = 'block';
	document.getElementById('link-back').style.display = 'block';
	document.getElementById('form-section').style.display = 'none';
} else if (params.get('error')) {
	const errors = {
		captcha: 'Captcha invalide, veuillez réessayer.',
		email: "Erreur lors de l'envoi du mail. Veuillez réessayer.",
		server: 'Une erreur est survenue. Veuillez réessayer.'
	};
	const el = document.getElementById('msg-error');
	el.textContent = errors[params.get('error')] || 'Une erreur est survenue. Veuillez réessayer.';
	el.style.display = 'block';
}

document.getElementById('forgot-form').action = API_URL + '/forgot-password';

window.renderCaptcha = function () {
	fetch(API_URL + '/api/config')
		.then(r => r.json())
		.then(config => {
			hcaptcha.render('hcaptcha-widget', { sitekey: config.hcaptchaSiteKey });
		});
};
