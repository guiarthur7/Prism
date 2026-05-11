<div align="center">
  <img src="https://cdn.dyskolos.fr/raw/QscL8w.png" alt="Prism Logo" width="90">
  <h1>Prism.</h1>
  <p><em>Le forum communautaire nouvelle génération</em></p>

  ![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)
  ![SQLite](https://img.shields.io/badge/SQLite-3-003B57?style=flat-square&logo=sqlite&logoColor=white)
  ![HTML5](https://img.shields.io/badge/HTML5-CSS3-E34F26?style=flat-square&logo=html5&logoColor=white)
  ![License](https://img.shields.io/badge/License-MIT-5380FF?style=flat-square)
</div>

---

## À propos

**Prism** est un forum communautaire dédié à l'astronomie, l'exploration spatiale et l'astronautique — observations célestes, lancements de fusées, actualités des agences spatiales, astrophotographie et bien plus. Construit en Go et JavaScript vanilla, il permet à ses membres de créer, partager et discuter de posts enrichis (texte, images, vidéos), de réagir via likes et commentaires, et de gérer leur profil entièrement depuis l'interface.

---

## Fonctionnalités

| Catégorie | Détail |
|---|---|
| **Authentification** | Inscription, connexion, sessions sécurisées, réinitialisation de mot de passe par e-mail |
| **Forum** | Listing des posts, filtres (récents, populaires, commentés), recherche |
| **Posts** | Création avec média (image/vidéo), édition et suppression (propriétaire uniquement) |
| **Interactions** | Système de likes toggle, commentaires, partage par lien |
| **Médias** | Upload images (JPG, PNG, GIF, WEBP) et vidéos (MP4, WEBM, MOV) · max 100 Mo |
| **Profil** | Avatar, pseudo, e-mail, historique posts / commentaires / likes |
| **Sécurité** | CORS configuré, validation serveur, suppression en cascade |

---

## Stack technique

```
┌─────────────────────────────────────────┐
│  Frontend                               │
│  HTML5 · CSS3 · JavaScript              │
│  Police custom : ChooseSpaces           │
│  Google Fonts  : Inter                  │
├─────────────────────────────────────────┤
│  Backend                                │
│  Go — serveur web  :8080                │
│  Go — API REST     :8081                │
│  Templating : html/template             │
├─────────────────────────────────────────┤
│  Base de données                        │
│  SQLite · github.com/glebarez/go-sqlite │
└─────────────────────────────────────────┘
```

---

## Structure du projet

```
forum-prism/
├── api/                    # Serveur API (port 8081)
│   ├── main.go             # Routes & middleware CORS
│   ├── database.go         # Init SQLite & migrations
│   ├── forum.go            # Handlers posts, likes, commentaires
│   ├── profil.go           # Handlers profil utilisateur
│   ├── login.go            # Authentification
│   ├── register.go         # Inscription
│   └── forgot_password.go  # Réinitialisation mot de passe
├── web/                    # Serveur web (port 8080)
│   ├── main.go             # Serveur statique + templates Go
│   ├── templates/
│   │   └── footer.html     # Composant footer réutilisable
│   └── public/
│       ├── assets/
│       │   ├── css/        # Feuilles de styles
│       │   ├── js/         # Scripts JavaScript
│       │   ├── images/     # Ressources statiques
│       │   ├── fonts/      # Police ChooseSpaces
│       │   └── uploads/    # Médias uploadés par les users
│       ├── index.html      # Page d'accueil
│       ├── forum.html      # Listing des posts
│       ├── post.html       # Détail d'un post
│       ├── createpost.html # Création de post
│       ├── profil.html     # Profil utilisateur
│       └── ...
├── database.db             # Base SQLite
└── .env                    # Configuration (BASE_URL, SMTP…)
```

---

## Installation & lancement

### Prérequis

- [Go 1.21+](https://go.dev/dl/)
- Git

### 1. Cloner le dépôt

```bash
git clone https://github.com/Dyskolos-Dev/forum-prism.git
cd forum-prism
```

### 2. Configurer l'environnement

```bash
cp .env.example .env
```

Éditer `.env` :

```env
BASE_URL=http://localhost:8080
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=your@email.com
SMTP_PASS=yourpassword
```

### 3. Lancer l'API

```bash
cd api
go run .
# → API démarrée sur http://localhost:8081
```

### 4. Lancer le serveur web

```bash
cd web
go run .
# → Serveur web démarré sur http://localhost:8080
```

Ouvrir [http://localhost:8080](http://localhost:8080)

---

## API — Endpoints principaux

| Méthode | Route | Description |
|---|---|---|
| `POST` | `/register` | Inscription |
| `POST` | `/login` | Connexion |
| `POST` | `/logout` | Déconnexion |
| `GET` | `/get-posts` | Liste tous les posts |
| `GET` | `/get-post?id=X` | Détail d'un post |
| `POST` | `/create-post` | Créer un post (auth) |
| `PUT` | `/api/update-post?id=X` | Modifier un post (propriétaire) |
| `DELETE` | `/api/delete-post?id=X` | Supprimer un post (propriétaire) |
| `GET` | `/api/comments?postId=X` | Commentaires d'un post |
| `POST` | `/api/comment` | Ajouter un commentaire (auth) |
| `GET` | `/api/like-status?postId=X` | Statut like utilisateur |
| `POST` | `/api/toggle-like?postId=X` | Liker / unliker (auth) |
| `GET` | `/api/profil` | Profil utilisateur connecté |
| `POST` | `/api/update-profil` | Mettre à jour le profil |
| `DELETE` | `/api/delete-profil` | Supprimer le compte |
| `GET` | `/api/profil/posts` | Posts de l'utilisateur |
| `GET` | `/api/profil/comments` | Commentaires de l'utilisateur |
| `GET` | `/api/profil/likes` | Likes de l'utilisateur |

---

## Schéma de base de données

```sql
Users               (id, email, username, password, pdp)
Post                (id, titre, contenu, auteurId, datePublication, nbVues, media)
Like                (id, userId, postId, dateAjout)
Commentaire         (id, contenu, auteurId, postId, datePublication)
PasswordResetTokens (id, userId, token, expiresAt, usedAt)
```

---

## Équipe

<table>
  <tr>
    <td align="center">
      <strong>Dyskolos</strong><br>
      <sub>Lead Developer · Infrastructure & Hosting</sub><br>
      <a href="https://github.com/Dyskolos-Dev">@Dyskolos-Dev</a>
    </td>
    <td align="center">
      <strong>Malsa</strong><br>
      <sub>Developer</sub><br>
      <a href="https://github.com/guiarthur7">@guiarthur7</a>
    </td>
    <td align="center">
      <strong>Xeax</strong><br>
      <sub>Developer</sub><br>
      <a href="https://github.com/Xeax">@Xeax</a>
    </td>
    <td align="center">
      <strong>Tatoune</strong><br>
      <sub>Developer</sub><br>
      <a href="https://github.com/TatouneYnov">@TatouneYnov</a>
    </td>
  </tr>
</table>

---

## Contribuer

1. Forker le projet
2. Créer une branche feature : `git checkout -b feature/ma-feature`
3. Commiter : `git commit -m "feat: description"`
4. Pusher : `git push origin feature/ma-feature`
5. Ouvrir une Pull Request

---

## Licence

Distribué sous licence **MIT**. Voir `LICENSE` pour plus d'informations.

---

<div align="center">
  <sub>Made with ♥ by <strong>Prism. team</strong></sub>
</div>
