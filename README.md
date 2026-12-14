#  MusicDex

**MusicDex** est une application web 
développée en Go qui permet de découvrir des artistes, de consulter leurs informations et d'explorer leurs musiques.
Le projet utilise des API externes pour 
récupérer des informations musicales et des 
biographies. Les données récupérées sont ensuite stockées localement afin de permettre leur recherche, leur filtrage et leur pagination directement en Go.

## Sommaire

- Présentation
- Fonctionnalités
- Technologies utilisées
- API externes et endpoints
- Installation
- Configuration
- Lancement du projet
- Pages et routes
- Organisation du projet
- Stockage des données

##  Présentation

MusicDex est une plateforme destinée aux passionnés de musique. Elle rassemble une collection d'artistes et permet aux 
utilisateurs de découvrir leur univers musical.

L'application propose une interface web permettant de consulter les artistes, de rechercher des musiques, d'appliquer des filtres
et de conserver une liste de favoris.

L'objectif du projet est également de mettre en pratique les notions de programmation en Go, notamment les requêtes HTTP, la 
manipulation de données, les structures, les fichiers JSON et l'utilisation d'API REST.

##  Fonctionnalités

### 1. Collection d'artistes
- Affichage d'une collection d'artistes.
- Consultation des informations d'un artiste.
- Affichage de sa biographie.
- Accès à sa page musicale.

### 2. Recherche
- Recherche d'artistes par leur nom.
- Recherche de musiques par leur titre.
- Affichage de l'artiste associé à une musique trouvée.
- Recherche effectuée manuellement en Go à partir des données disponibles localement.

### 3. Filtres
- Filtrage des artistes par nom.
- Filtrage par genre musical.
- Filtrage par nationalité.
- Possibilité de combiner plusieurs filtres.
- Filtrage des musiques selon différents critères, notamment l'année de sortie et le nombre de vues.

### 4. Pagination
- Affichage des artistes sur plusieurs pages.
- Choix du nombre d'artistes affichés par page.
- Navigation entre les pages.
- Adaptation de la pagination aux résultats des filtres.

### 5. Favoris
- Ajout d'artistes aux favoris.
- Consultation de la liste des favoris.
- Suppression d'artistes des favoris.
- Conservation des favoris dans un fichier JSON.

Les favoris sont communs aux visiteurs : aucune création de compte n'est nécessaire.

### 6. Informations sur les artistes
- Récupération de biographies grâce à Wikipedia.
- Consultation des musiques associées aux artistes.
- Lecture des musiques à l'aide du lecteur YouTube intégré.

##  Technologies utilisées

- Go : Langage principal et logique serveur 
- HTML : Structure des pages 
- CSS : Mise en forme et design 
- JSON : Stockage des données 
- YouTube Data API v3 : Récupération des informations musicales 
- Wikipedia REST API : Récupération des biographies 
- Git et GitHub : Gestion des versions du projet 

##  API externes et endpoints

MusicDex utilise deux API externes : YouTube Data API v3 et Wikipedia REST API.

### 1. YouTube Data API v3

L'API YouTube est utilisée pour rechercher les chaînes des artistes, récupérer leurs vidéos musicales et obtenir les statistiques 
associées.

**Endpoints exploités :**

#### A. `search.list` – Recherche d'une chaîne YouTube

```text
GET https://www.googleapis.com/youtube/v3/search
```

Utilisé dans la fonction `RechercheChaineArtiste()`.

Paramètres principaux :
- `part=snippet` : demande les informations descriptives.
- `q` : nom de l'artiste recherché.
- `type=channel` : limite la recherche aux chaînes YouTube.
- `key` : clé API.

Cette requête permet de récupérer l'identifiant de la chaîne de l'artiste.

#### B. `search.list` – Récupération des vidéos d'une chaîne

```text
GET https://www.googleapis.com/youtube/v3/search
```

Utilisé dans la fonction `MusicYoo()`.

Paramètres principaux :
- `part=snippet` : récupère les informations des vidéos.
- `type=video` : recherche des vidéos.
- `channelId` : identifiant de la chaîne de l'artiste.
- `maxResults=50` : récupère jusqu'à 50 résultats par requête.
- `pageToken` : permet de parcourir les pages de résultats.
- `key` : clé API.

Les informations récupérées comprennent notamment le titre, l'identifiant et la date de publication des vidéos.

#### C. `videos.list` – Récupération des statistiques des vidéos

```text
GET https://www.googleapis.com/youtube/v3/videos
```

Également utilisé dans la fonction `MusicYoo()`.

Paramètres principaux :
- `part=statistics` : demande les statistiques des vidéos.
- `id` : liste des identifiants des vidéos.
- `key` : clé API.

Cet endpoint permet notamment de récupérer le nombre de vues de chaque vidéo.

Les informations musicales récupérées sont ensuite enregistrées localement dans un fichier JSON pour être exploitées par MusicDex.

### 2. Wikipedia REST API

Wikipedia est utilisée pour récupérer les biographies des artistes.

#### A. `page/summary/{title}` – Récupération d'une biographie

```text
GET https://en.wikipedia.org/api/rest_v1/page/summary/{title}
```

Cet endpoint permet de récupérer un résumé de la page Wikipedia correspondant à un artiste.

La biographie est ensuite affichée sur la page détaillée de l'artiste.

##  Installation

### Prérequis

Avant de lancer le projet, il faut disposer de :

- [Go](https://go.dev/dl/) (version compatible avec le fichier `go.mod`).
- [Git](https://git-scm.com/).
- Une clé API YouTube Data API v3.

### 1. Récupérer le projet

Cloner le dépôt GitHub :

```bash
git clone https://github.com/Titi09654/ProjetDataDex.git
```

Accéder au dossier du projet :

```bash
cd ProjetDataDex
```

### 2. Télécharger les dépendances

Exécuter :

```bash
go mod tidy
```

##  Configuration

Pour utiliser YouTube Data API v3, il faut créer un fichier nommé `Api_clé.env` à la racine du projet.

Ajouter la clé API sous cette forme :

```env
YOUTUBE_API_KEY="VOTRE_CLE_API"
```

Remplacer `VOTRE_CLE_API` par votre propre clé.

##  Lancement du projet

Depuis la racine du projet, lancer le serveur web avec :

```bash
go run ./Serveur_web
```

Une fois le serveur démarré, ouvrir son navigateur à l'adresse :

```text
http://localhost:8080
```

##  Pages et routes

- **Routes**

 - `/` : Page d'accueil 
 - `/collection` : Collection complète des artistes 
- `/recherches` : Recherche d'artistes et de musiques 
- `/artist/{id}` : Informations détaillées sur un artiste 
- `/artist/music/{id}` : Musiques d'un artiste 
- `/artist/music/recherche` : Recherche de musiques associées à un artiste 
- `/favoris` : Liste des artistes favoris 
- `/apropos` : Présentation du projet et retour d'expérience 

##  Organisation du projet

Le projet est organisé en plusieurs packages afin de séparer les responsabilités :

```text
ProjetMusicDex/
│
├── Serveur_web/
│   └── main.go
│
├── artists/
│   └── Gestion des artistes
│
├── recherches/
│   └── Gestion des recherches
│
├── filtres/
│   └── Filtrage des artistes et des musiques
│
├── pagination/
│   └── Gestion de la pagination
│
├── favoris/
│   └── Gestion des favoris
│
├── musique/
│   └── Stockage et importation des musiques
│
├── yootube/
│   └── Communication avec YouTube Data API
│
├── wikipedia/
│   └── Communication avec Wikipedia
│
├── handlers/
│   └── Gestion des requêtes HTTP
│
├── cmd/
│   └── recuperation/
│       └── main.go
│
├── templates/
│   └── Pages HTML
│
├── static/
│   └── Images et logo
│
├── statics/
│   └── Fichiers CSS
│
├── data/
│   └── Fichiers JSON
│
├── Api_clé.env
├── .gitignore
├── go.mod
└── README.md
```

##  Stockage des données

MusicDex utilise des fichiers JSON pour conserver certaines données localement.

- **Collection d'artistes :** définie directement dans le code.
- **Musiques :** enregistrées dans un fichier JSON après leur récupération depuis YouTube.
- **Favoris :** identifiants des artistes enregistrés dans un fichier JSON.
- **Progression de récupération :** informations permettant de reprendre l'importation des musiques lorsque celle-ci est 
interrompue.

Cette organisation permet de limiter les requêtes vers les API externes et de manipuler les données directement en Go.

##  Auteur

Projet réalisé dans le cadre d'un projet pédagogique de développement web avec le langage Go Par:
- Mahamat Ben Mahamat Tahir
- Kouame thiery henri