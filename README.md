# Shell Shop

Plateforme e-commerce en ligne de commande, écrite en Go. Les clients parcourent le catalogue, remplissent un panier, paient et suivent leurs commandes ; les administrateurs gèrent les commandes, les produits et les utilisateurs. Les deux applications sont des interfaces terminal (TUI) construites avec [Charmbracelet](https://charm.land) (bubbletea, bubbles, huh, lipgloss) et sont aussi accessibles en **SSH**.

```
 terminal            terminal             ssh -p 2222        ssh -p 2223
 cmd/client          cmd/admin            (appli client)     (appli admin)
     \                  |                      |                  /
      \                 |                      |                 /
       +----------------+----------+-----------+----------------+
                                    |   internal/apiclient (client HTTP typé)
                                    v
                         API HTTP  (net/http, sans framework)
                                    |
                         service -> domain <- repository
                                    |
                              PostgreSQL (database/sql)
```

Le serveur API est le **seul** processus qui touche la base de données. Les deux TUI, dans un terminal ou en SSH, passent par lui.

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Aperçu](#aperçu)
3. [Prérequis](#prérequis)
4. [Démarrage](#démarrage)
5. [Architecture](#architecture)
6. [Déploiement en ligne](#déploiement-en-ligne)
7. [Tests](#tests)
8. [Commandes make](#commandes-make)
9. [Configuration et ports](#configuration-et-ports)
10. [Choix de conception](#choix-de-conception)
11. [Dépannage](#dépannage)

## Fonctionnalités

| Domaine | Fonctionnalités |
|---|---|
| Compte | Inscription, confirmation par code à 6 chiffres (valable 15 min), connexion / déconnexion, mot de passe oublié |
| Catalogue | Recherche par nom, description, catégorie ou prix (HT ou TTC) |
| Panier | Ajouter, changer la quantité, retirer ; total TTC ; livraison toujours gratuite ; un panier par compte (identifiant `BSK-…`) |
| Paiement | Numéro de carte, expiration, CVC (pas de prestataire de paiement) ; crée une commande `CMD-…` à partir d'une copie figée du panier |
| Commandes | Historique avec statut et date, détail avec lignes et historique des statuts |
| Admin : commandes | Lister toutes les commandes (filtre par client), changer le statut selon les transitions autorisées (un motif est obligatoire pour annuler), créer une commande pour un client |
| Admin : produits | Lister, rechercher, ajouter (identifiant `PDT-…`) ; la catégorie se choisit dans une liste, avec une page pour en créer une nouvelle |
| Admin : utilisateurs | Lister, rechercher, créer, modifier, confirmer, supprimer |
| SSH | L'appli client sur le port 2222 et l'appli admin sur le port 2223, avec toutes les fonctionnalités |

Statuts d'une commande : `en attente` → `payé` → `en cours de livraison` → `livré` ; `annulé` (avec un motif) est possible depuis tout statut non final. Les prix sont stockés en centimes hors taxes ; le prix TTC vaut `arrondi(HT × 1,20)`.

## Aperçu

Captures réelles des applications, prises en SSH (`ssh -p 2222 localhost` pour le client, `ssh -p 2223 localhost` pour l'admin). L'interface est en anglais.

### Application client

Accueil, puis connexion :

```text
Shell Shop

Welcome. What would you like to do?

> Log in
  Create an account
  Confirm my account
  Forgot my password
  Quit

up/down: move  enter: select  q: quit
```

Création d'un compte (le code de confirmation arrive par e-mail, visible dans Mailpit) :

```text
Shell Shop

Create an account

┃ Email
┃ >

  Username
  >

  First name
  >

  Last name
  >

  Password
  >

  Repeat the password
  >

enter: next  up: previous field  esc: back
```

Catalogue, avec ajout au panier (`a`) :

```text
Shell Shop

Products

Search: name, category, description or a price in cents

  Name                         Category      Price TTC
  404 socks                    Clothing        14,40 €
  Desk mat                     Accessories     30,00 €
  Mechanical keyboard          Hardware       100,00 €
> Monitor arm                  Hardware        78,00 €
  Raspberry Pi 5 kit           Hardware       114,00 €
  Shell scripting notebook     Books            9,60 €
  Terminal sticker pack        Accessories      6,00 €
  The Go Programming Language  Books           45,60 €
  USB-C cable                  Hardware        12,00 €
  git commit mug               Accessories     18,00 €

PDT-S9P388  Gas-spring arm for screens up to 32 inches

Added Monitor arm. Cart: 3 item(s), 122,40 €.

/: search  up/down: move  a: add to cart  esc: back
```

Panier, puis paiement :

```text
Shell Shop

Cart  BSK-QBPB21

> 404 socks                      1 x    14,40 €      14,40 €
  Desk mat                       1 x    30,00 €      30,00 €
  Monitor arm                    1 x    78,00 €      78,00 €

Total: 122,40 €

up/down: move  +/-: quantity  d: remove  p: pay  esc: back
```

```text
Shell Shop

Payment

Total to pay: 122,40 €

┃ Card number
┃ >

  Expiry month (MM)
  >

  Expiry year (YYYY)
  >

  CVC
  >

enter: next  up: previous field  esc: back to the cart  ctrl+c: quit
```

Reçu, puis historique des commandes :

```text
Shell Shop

Payment accepted

Order CMD-0N1J0Y  payé
Placed 2026-11-28 17:48  from basket BSK-QBPB21

  404 socks                      1 x    14,40 €      14,40 €
  Desk mat                       1 x    30,00 €      30,00 €
  Monitor arm                    1 x    78,00 €      78,00 €

Total: 122,40 €

History
  2026-11-28 17:48  payé

enter: back to the menu  q: quit
```

```text
Shell Shop

Orders

> CMD-0N1J0Y   payé                       122,40 €  2026-11-28 17:48

up/down: move  enter: details  esc: back
```

### Application administrateur

Menu, puis liste de toutes les commandes :

```text
Shell Shop - Administration

What would you like to manage?

> Orders
  New order
  Products
  Users
  Log out

up/down: move  enter: select  q: quit
```

```text
Shell Shop - Administration

Orders

> CMD-0N1J0Y   user 31    payé                       122,40 €  2026-11-28 17:48
  CMD-ZNXE11   user 25    payé                        57,60 €  2026-11-26 18:45
  CMD-5B67PW   user 12    payé                        86,40 €  2026-11-26 18:26

up/down: move  enter: details  f: filter by user  esc: back
```

Détail d'une commande, puis changement de statut (seules les transitions autorisées sont proposées) :

```text
Shell Shop - Administration

Order CMD-0N1J0Y  payé
Placed 2026-11-28 17:48  from basket BSK-QBPB21

  404 socks                      1 x    14,40 €      14,40 €
  Desk mat                       1 x    30,00 €      30,00 €
  Monitor arm                    1 x    78,00 €      78,00 €

Total: 122,40 €

History
  2026-11-28 17:48  payé
Customer id 31

s: change the status  esc: back to the list
```

```text
Shell Shop - Administration

Change the status of CMD-0N1J0Y  (now: payé)

┃ Move the order to
┃ > en cours de livraison
┃   annulé
enter: next  esc: cancel
```

Produits (prix HT et TTC) :

```text
Shell Shop - Administration

Products

Search: name, category, description or a price in cents

  ID          Name                       Category       Price HT  Price TTC
> PDT-W3VXMM  404 socks                  Clothing        12,00 €    14,40 €
  PDT-GSQSG8  Desk mat                   Accessories     25,00 €    30,00 €
  PDT-SF8X26  Mechanical keyboard        Hardware        83,33 €   100,00 €
  PDT-S9P388  Monitor arm                Hardware        65,00 €    78,00 €
  PDT-T9N0T8  Raspberry Pi 5 kit         Hardware        95,00 €   114,00 €
  PDT-T5910A  Shell scripting notebook   Books            8,00 €     9,60 €
  PDT-4QRP2F  Terminal sticker pack      Accessories      5,00 €     6,00 €
  PDT-HKDH6F  The Go Programming Langua… Books           38,00 €    45,60 €

HT and TTC (with VAT). Socks not found, so you wear these instead

/: search  up/down: move  n: new product  esc: back
```

Nouveau produit : la catégorie se choisit dans une liste (les catégories déjà utilisées) ; « + New category... » ouvre une page à part pour en saisir une nouvelle, puis on revient au formulaire :

```text
Shell Shop - Administration

New product

  Name
  > Desk lamp

┃ Category
┃   Accessories
┃   Books
┃   Clothing
┃   Hardware
┃ > + New category...

  Description (optional)
  >

  Price HT in euros (the VAT is added by the server)
  >

enter: next  up: previous field  esc: cancel
```

```text
Shell Shop - Administration

New category

A category exists as soon as a product uses it.

┃ Name of the new category
┃ >

enter: use this category  esc: back to the product
```

## Prérequis

**Docker** (avec Compose) et **make**. Go n'est pas nécessaire sur votre machine : chaque commande Go s'exécute dans le conteneur `go`.

## Démarrage

```sh
cp .env.example .env     # puis changez les mots de passe
make up                  # démarre go + base de données + mailpit
make seed                # crée l'administrateur et les produits de démonstration
make run-server          # terminal 1 : l'API HTTP et les deux serveurs SSH
```

Puis, dans d'autres terminaux, lancez les applications :

```sh
make run-client          # l'application client
make run-admin           # l'application administrateur
```

ou en SSH (les applications demandent leur propre connexion, SSH n'authentifie personne) :

```sh
ssh -p 2222 localhost    # l'application client
ssh -p 2223 localhost    # l'application administrateur
```

Si votre client SSH signale que la clé de l'hôte a changé après un redémarrage, supprimez l'ancienne entrée (`ssh-keygen -R "[localhost]:2222"`) ou connectez-vous avec `-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null`.

**Comptes.** L'administrateur est `ADMIN_EMAIL` / `ADMIN_PASSWORD` de votre `.env`. Un client s'inscrit depuis l'application client : le code de confirmation est envoyé par e-mail et le serveur de messagerie de développement **Mailpit** affiche chaque message sur <http://localhost:8026>.

**Paiement.** Deux modes, choisis par `PAYMENT_PROVIDER` dans `.env` :

- `local` (par défaut) : pas de prestataire. Tout numéro de carte de 13 à 19 chiffres, avec une date d'expiration future et un CVC de 3 ou 4 chiffres, est accepté, par exemple `4111 1111 1111 1111`, `12 / 2030`, `123`.
- `stripe` : le paiement passe par l'**environnement de test de Stripe** avec [stripe-go](https://github.com/stripe/stripe-go). Il faut une clé secrète de test (`STRIPE_SECRET_KEY=sk_test_...`, depuis <https://dashboard.stripe.com/test/apikeys>) ; une clé réelle (`sk_live_...`) est refusée au démarrage. Seules les cartes de test de Stripe sont acceptées (autre numéro : message d'erreur) :

| Numéro | Résultat |
|---|---|
| `4242 4242 4242 4242` | paiement accepté (Visa) ; aussi `4000 0566 5566 5556` (Visa débit), `5555 5555 5555 4444` (Mastercard), `3782 822463 10005` (Amex), `6011 1111 1111 1117` (Discover) |
| `4000 0000 0000 0002` | carte refusée |
| `4000 0000 0000 9995` | fonds insuffisants |
| `4000 0000 0000 0069` | carte expirée |
| `4000 0000 0000 0127` | CVC incorrect |

Date d'expiration future et CVC à 3 chiffres au choix. Chaque paiement apparaît dans le tableau de bord de test de Stripe (« Payments ») ; la référence `pi_...` est enregistrée dans la commande et affichée sur le reçu. Si le serveur ne peut pas enregistrer la commande après un paiement accepté, le paiement est remboursé. Stripe n'accepte pas les numéros de carte bruts sur son API sans activation spéciale : le numéro saisi sert donc à choisir la carte de test correspondante, et n'est jamais envoyé à Stripe.

Dans tous les cas, les données de carte sont vérifiées puis jetées : elles ne sont jamais stockées ni écrites dans les journaux.

### Touches

| Écran | Touches |
|---|---|
| Menus et listes | `haut` / `bas` (ou `k` / `j`), `entrée` pour choisir, `échap` pour revenir, `q` pour quitter |
| Formulaires | `entrée` ou `bas` champ suivant, `haut` ou `shift+tab` champ précédent, `échap` retour |
| Produits (client) | `/` recherche, `a` ajouter au panier |
| Panier | `+` / `-` quantité, `d` retirer, `p` payer |
| Commandes (admin) | `f` filtrer par client, `entrée` détail, `s` changer le statut |
| Produits et utilisateurs (admin) | `/` recherche, `n` nouveau, `e` modifier (utilisateurs), `c` confirmer (utilisateurs), `d` supprimer (utilisateurs) |
| Partout | `ctrl+c` quitte |

## Architecture

L'architecture est en couches, dans l'esprit de la « clean architecture » adaptée à Go. **Les imports ne vont que vers l'intérieur** : le domaine ne connaît rien du reste, les services ne connaissent ni HTTP ni SQL.

### Les couches

```
                       cmd/server   (câblage manuel : crée et relie tout)
                            |
        +-------------------+--------------------+
        |                                        |
 internal/handler                      internal/repository
 HTTP : routes, middleware, DTO        SQL : database/sql, migrations
        |                                        |
        v                                        |
 internal/service                                |
 cas d'usage (comptes, panier, commandes...)     |
        |                                        |
        +---------------> internal/domain <------+
                          entités, règles métier, erreurs,
                          interfaces des repositories
                          (n'importe rien du projet)
```

| Couche | Paquet | Peut importer | Ne doit jamais importer |
|---|---|---|---|
| Entités et contrats | `internal/domain` | la bibliothèque standard uniquement | un autre paquet du projet |
| Cas d'usage | `internal/service` | `domain` | `handler`, `repository`, `net/http`, `database/sql` |
| Livraison (HTTP) | `internal/handler` | `service`, `domain` | `repository`, `database/sql` |
| Persistance | `internal/repository` | `domain` | `service`, `handler` |
| Câblage | `cmd/server` | tout | rien |

### Le trajet d'une requête

```
TUI (terminal ou SSH)
  └─ internal/apiclient        méthodes typées, jeton Bearer
       └─ HTTP / JSON
            └─ internal/handler     ServeMux → middleware (auth, admin) → handler → DTO
                 └─ internal/service     cas d'usage
                      └─ internal/domain      entités, règles, interfaces
                           ▲
                           └─ internal/repository     database/sql, implémente les interfaces du domaine
                                └─ PostgreSQL
```

Exemple, « payer le panier » : le TUI appelle `apiclient.Pay` → `POST /cart/pay` → le middleware vérifie le jeton → `OrderHandler.Pay` décode le JSON → `OrderService.Pay` valide la carte, fige le panier en commande et appelle les repositories **dans une seule transaction** → le repository exécute le SQL → la réponse remonte en JSON, le TUI affiche le reçu.

### Organisation du code

```
cmd/server          API HTTP, serveurs SSH, commande `seed`
cmd/client          application client (terminal)
cmd/admin           application administrateur (terminal)

internal/domain     entités, règles métier, erreurs, interfaces des repositories (n'importe rien)
internal/service    cas d'usage (comptes, catalogue, panier, commandes, administration des utilisateurs)
internal/repository repositories database/sql, migrations (internal/repository/migrations)
internal/handler    handlers HTTP, routes, middleware, structures requête / réponse (un dto_*.go par fonctionnalité)
internal/auth       hachage des mots de passe, jetons de session, codes de vérification
internal/mail       envoi d'e-mails (SMTP / journal)
internal/payment    passerelles de paiement (local, Stripe en mode test)
internal/id         identifiants métier (PDT-, BSK-, CMD-)
internal/config     lecture de la configuration (variables d'environnement)
internal/apiclient  client HTTP typé utilisé par les deux applications
internal/tui        modèles bubbletea : client, admin, ui (styles partagés), uitest (outil de test)
internal/ssh        serveurs SSH wish qui hébergent les deux applications

postgres/           script qui crée la base de test
docs/               documentation détaillée et liste des tâches
```

### Règles à retenir

- **Les interfaces des repositories vivent dans `domain`.** En Go une interface est satisfaite implicitement : `repository` les implémente sans rien importer de plus, et la dépendance pointe vers l'intérieur.
- **Chaque handler déclare la petite interface de service dont il a besoin.** Les tests de handlers passent un faux service ; le vrai `*service.AuthService` la satisfait.
- **Le câblage est manuel** dans `cmd/server/main.go` : `repository.NewUserRepo(db)` → `service.NewAuthService(repo)` → `handler.NewAuthHandler(svc)`. Pas de conteneur d'injection.
- **Les DTO** (avec les balises `json`) sont dans `handler`, un fichier par fonctionnalité ; les entités du `domain` n'ont pas de balises. Le handler convertit DTO ⇄ domaine.
- **Les erreurs** : `domain` définit des erreurs sentinelles (`ErrNotFound`, `ErrEmailTaken`...). `repository` traduit les erreurs SQL vers elles ; `handler` les traduit en codes HTTP.
- **`context.Context`** est le premier paramètre de chaque méthode de service et de repository.
- Le SQL n'existe que dans `repository`, le HTTP que dans `handler`, les règles métier que dans `domain` et `service`.

### Les TUI et le SSH

Chaque application est un modèle bubbletea (`Init` / `Update` / `View`). Un appel à l'API est une commande (`tea.Cmd`) qui renvoie un message au modèle ; l'interface ne se bloque donc jamais. Les deux TUI parlent à l'API uniquement par `internal/apiclient`.

Le serveur SSH ([wish](https://github.com/charmbracelet/wish), `internal/ssh`) lance la même application bubbletea dans la session SSH :

- le port **2222** héberge `internal/tui/client`, le port **2223** héberge `internal/tui/admin` ;
- SSH n'est qu'un transport : l'écran de connexion de l'application est la vraie porte ;
- **un client API par session** : deux personnes connectées en même temps ne partagent jamais une connexion. Quand l'application se termine (quitter, terminal fermé, connexion coupée), le jeton de la session est révoqué ;
- la clé d'hôte est créée au premier démarrage dans `SSH_HOST_KEY_PATH` et réutilisée ensuite.

Détails et raisons : [docs/03-architecture.md](docs/03-architecture.md).

## Déploiement en ligne

Pour une démonstration en direct, l'application peut tourner sur un serveur derrière le reverse proxy **Traefik** : le professeur se connecte depuis son terminal avec `ssh -p 2222 shop.<domaine>` (client) ou `ssh -p 2223 shop.<domaine>` (admin).

- L'API et l'interface Mailpit passent par Traefik, en HTTPS (Let's Encrypt). L'interface Mailpit est protégée par un identifiant (elle affiche tous les codes envoyés).
- SSH n'est pas du HTTP : Traefik ne peut pas le router par nom, ses deux ports sont donc publiés directement ; c'est l'enregistrement DNS qui donne le nom.
- La base de données n'est jamais exposée.

Fichiers : `Dockerfile.prod`, `compose.prod.yaml`, `.env.prod.example` (à copier en `.env.prod`). Marche à suivre complète : [docs/08-deployment.md](docs/08-deployment.md).

```sh
cp .env.prod.example .env.prod      # puis remplir les noms de domaine et les mots de passe
docker compose -f compose.prod.yaml --env-file .env.prod up -d --build
docker compose -f compose.prod.yaml --env-file .env.prod exec app server seed
```

## Tests

```sh
make test       # go test ./... dans le conteneur
make cover      # avec la couverture
make vet        # analyse statique
```

Les tests des repositories utilisent une base séparée (`TEST_DATABASE_URL`, créée par `postgres/init-db.sh`) : les données de développement ne sont jamais touchées. Les TUI sont testés sans terminal (`internal/tui/uitest`) et les serveurs SSH par de vraies connexions SSH (`internal/ssh`).

## Commandes make

| Cible | Description |
|---|---|
| `make up` / `make down` | Démarre / arrête les services compose (les données de la base sont conservées) |
| `make ps` / `make logs` | État des conteneurs / suivre les journaux (`SERVICE=go` pour en cibler un) |
| `make sh` | Shell dans le conteneur `go` |
| `make fmt` / `make vet` | Formater / analyse statique |
| `make test` / `make cover` | Lancer les tests / avec couverture |
| `make build` / `make tidy` | Compiler tous les paquets / synchroniser `go.mod` |
| `make run-server` | Lancer l'API HTTP et les serveurs SSH |
| `make seed` | Créer l'administrateur et les produits de démonstration (sans danger si relancé) |
| `make run-client` / `make run-admin` | Lancer l'application client / admin |
| `make db` / `make db-query SQL="…"` | `psql` sur la base de développement / exécuter une requête |
| `make db-reset` | Effacer la base de développement (développement uniquement) |
| `make dist` | Construire l'archive de livraison `shell-shop.zip` |

Toute autre commande : `make go ARGS="test ./internal/repository"`.

## Configuration et ports

Variables d'environnement lues depuis `.env` (voir `.env.example`) :

| Variable | Rôle | Défaut |
|---|---|---|
| `DATABASE_URL` | DSN PostgreSQL (obligatoire) | aucun |
| `TEST_DATABASE_URL` | base utilisée par les tests | aucun |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_DB_TEST` | lues par Compose pour le service de base de données | voir `.env.example` |
| `LISTEN_ADDR` | adresse de l'API HTTP | `:8080` |
| `MAIL_PROVIDER` | `smtp` (Mailpit) ou `log` (messages écrits dans le journal du serveur, développement uniquement) | `smtp` |
| `SMTP_ADDR`, `MAIL_FROM` | serveur de messagerie et expéditeur | `mailpit:1025`, `no-reply@shop.local` |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | administrateur créé par `make seed` | aucun |
| `SSH_CLIENT_ADDR`, `SSH_ADMIN_ADDR` | adresses d'écoute SSH | `:2222`, `:2223` |
| `SSH_HOST_KEY_PATH` | clé d'hôte SSH, créée au premier démarrage | `.ssh/shell_shop_ed25519` |
| `PAYMENT_PROVIDER` | `local` ou `stripe` (mode test) | `local` |
| `STRIPE_SECRET_KEY` | clé secrète de test Stripe (`sk_test_...`), obligatoire avec `stripe` | aucun |

Les programmes `client` et `admin` acceptent `-api <url>` (défaut `http://localhost:8080`, c'est-à-dire le serveur qui tourne dans le même conteneur).

| Port de la machine | Service |
|---|---|
| 8081 | API HTTP (port 8080 du conteneur) |
| 2222 / 2223 | SSH : application client / application admin |
| 8026 | Interface web de Mailpit |
| 1026 | SMTP de Mailpit |
| 5433 | PostgreSQL (port 5432 du conteneur) |

Si un port est déjà utilisé sur votre machine, changez le numéro de gauche dans `compose.yaml`.

## Choix de conception

- **Mots de passe** : hachés avec PBKDF2 et un sel par utilisateur ; comparaisons en temps constant.
- **Sessions** : jetons aléatoires opaques ; seule leur empreinte SHA-256 est stockée. La déconnexion, ou une réinitialisation du mot de passe, termine les sessions.
- **Codes de confirmation et de réinitialisation** : aléatoires, valables 15 minutes, stockés hachés et jamais écrits dans le journal du serveur. La connexion, « mot de passe oublié » et « renvoyer le code » ne révèlent jamais si une adresse e-mail a un compte.
- **Argent** : des centimes entiers. Une commande est une **copie figée** du panier au moment du paiement (nom et prix tels qu'ils étaient) : modifier un produit plus tard ne réécrit pas l'historique. Le paiement, la création de la commande et le vidage du panier se font dans une seule transaction.
- **Carte bancaire** : validée puis jetée, jamais stockée, jamais écrite dans les journaux, jamais répétée dans une erreur.
- **Autorisations** : la commande d'un autre utilisateur répond 404, pas 403. Un administrateur ne peut ni se supprimer ni se rétrograder, le dernier administrateur est protégé, et un utilisateur qui a des commandes ne peut pas être supprimé.
- **SSH** : simple transport. Chaque session SSH a son propre client API, dont le jeton est révoqué à la fin de l'application.

Toutes les décisions et leurs raisons : [docs/02-decisions.md](docs/02-decisions.md).

## Documentation

[`docs/`](docs/README.md) (en anglais) : vue d'ensemble, décisions, architecture, modèle de domaine, contrat d'API, schéma de base de données, et liste numérotée des tâches qui ont servi à construire le projet.

## Dépannage

- **« address already in use »** au démarrage du serveur : un autre `make run-server` tourne encore (arrêtez-le), ou un autre programme utilise 2222 / 2223 (voir les ports ci-dessus).
- **Le serveur n'atteint pas la base de données** : lancez `make ps` ; le service `database` doit être `healthy`. Après un redémarrage de la machine, relancez `make up`.
- **Pas d'e-mail de confirmation** : ouvrez <http://localhost:8026>. Dans l'application client, « Confirm my account » puis `ctrl+r` demande un nouveau code.
- **Repartir de zéro** : `docker compose down -v` (supprime la base de données de ce projet), puis `make up` et `make seed`.
