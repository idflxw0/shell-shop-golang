# Shell Shop

Plateforme e-commerce en ligne de commande, écrite en Go. Deux applications terminal : une pour les clients (catalogue, panier, paiement, commandes) et une pour les administrateurs (commandes, produits, utilisateurs). Elles sont construites avec [Charmbracelet](https://charm.land) (bubbletea, bubbles, huh, lipgloss) et utilisables dans un terminal ou en SSH.

Côté serveur, tout passe par une API HTTP en `net/http`, sans framework. C'est le seul processus qui parle à PostgreSQL (via `database/sql`), et les deux TUI utilisent le même client HTTP typé.

## Sommaire

- [Fonctionnalités](#fonctionnalités)
- [Aperçu](#aperçu)
- [Lancer le projet](#lancer-le-projet)
- [Architecture](#architecture)
- [Tests](#tests)
- [Déploiement en ligne](#déploiement-en-ligne)
- [Commandes make](#commandes-make)
- [Configuration et ports](#configuration-et-ports)
- [Choix techniques](#choix-techniques)
- [Dépannage](#dépannage)

## Fonctionnalités

**Client**

- inscription, confirmation par code à 6 chiffres (valable 15 minutes), connexion, mot de passe oublié
- recherche dans le catalogue par nom, description, catégorie ou prix
- panier avec quantités, total TTC et livraison gratuite, identifié par un `BSK-…`
- paiement par carte, qui crée une commande `CMD-…` à partir d'une copie figée du panier
- historique des commandes, avec statut, date et détail

**Administrateur**

- commandes : liste, filtre par client, changement de statut, création pour un client
- produits : liste, recherche, ajout, catégorie choisie dans une liste ou créée à la volée
- utilisateurs : liste, création, modification, confirmation, suppression

Les deux applications sont aussi servies en SSH : port 2222 pour le client, 2223 pour l'admin.

## Aperçu

Captures réelles des applications, prises en SSH (`ssh -p 2222 localhost` pour le client, `ssh -p 2223 localhost` pour l'admin). L'interface est en anglais.

### Application client

Accueil, puis catalogue avec ajout au panier (`a`) :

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

Détail d'une commande et changement de statut. Seules les transitions autorisées sont proposées :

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

Nouveau produit. La catégorie se choisit parmi celles déjà utilisées ; « + New category... » ouvre une page séparée, puis on revient au formulaire :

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

## Lancer le projet

Il faut **Docker** (avec Compose) et **make**. Go n'est pas nécessaire sur la machine : chaque commande Go s'exécute dans le conteneur `go`.

```sh
cp .env.example .env     # puis changez les mots de passe
make up                  # démarre go + base de données + mailpit
make seed                # crée l'administrateur et les produits de démonstration
make run-server          # terminal 1 : l'API HTTP et les deux serveurs SSH
```

Puis, dans d'autres terminaux :

```sh
make run-client          # l'application client
make run-admin           # l'application administrateur
```

ou en SSH (les applications demandent leur propre connexion, SSH n'authentifie personne) :

```sh
ssh -p 2222 localhost    # l'application client
ssh -p 2223 localhost    # l'application administrateur
```

Si le client SSH signale que la clé de l'hôte a changé après un redémarrage, supprimez l'ancienne entrée (`ssh-keygen -R "[localhost]:2222"`) ou utilisez `-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null`.

L'administrateur est `ADMIN_EMAIL` / `ADMIN_PASSWORD` du `.env`. Un client s'inscrit depuis l'application : le code de confirmation part par e-mail et **Mailpit** l'affiche sur <http://localhost:8026>.

### Paiement

Deux modes, choisis par `PAYMENT_PROVIDER` dans `.env`.

`local` (par défaut) ne contacte aucun prestataire : tout numéro de carte de 13 à 19 chiffres, avec une date future et un CVC de 3 ou 4 chiffres, est accepté, par exemple `4111 1111 1111 1111`, `12 / 2030`, `123`.

`stripe` passe par l'**environnement de test** de Stripe avec [stripe-go](https://github.com/stripe/stripe-go). Il faut une clé de test (`STRIPE_SECRET_KEY=sk_test_...`, depuis <https://dashboard.stripe.com/test/apikeys>) ; une clé réelle (`sk_live_...`) est refusée au démarrage. Seules les cartes de test de Stripe sont acceptées :

| Numéro | Résultat |
|---|---|
| `4242 4242 4242 4242` | paiement accepté (Visa) ; aussi `4000 0566 5566 5556` (Visa débit), `5555 5555 5555 4444` (Mastercard), `3782 822463 10005` (Amex), `6011 1111 1111 1117` (Discover) |
| `4000 0000 0000 0002` | carte refusée |
| `4000 0000 0000 9995` | fonds insuffisants |
| `4000 0000 0000 0069` | carte expirée |
| `4000 0000 0000 0127` | CVC incorrect |

Date d'expiration future et CVC à 3 chiffres au choix. Chaque paiement apparaît dans le tableau de bord de test de Stripe (« Payments ») ; la référence `pi_...` est enregistrée dans la commande et affichée sur le reçu. Si la commande ne peut pas être enregistrée après un paiement accepté, le paiement est remboursé. Stripe n'accepte pas les numéros de carte bruts sans activation spéciale : le numéro saisi sert uniquement à choisir la carte de test correspondante, et n'est jamais envoyé à Stripe.

Dans les deux modes, les données de carte sont vérifiées puis jetées : jamais stockées, jamais écrites dans les journaux.

### Touches

| Écran | Touches |
|---|---|
| Menus et listes | `haut` / `bas` (ou `k` / `j`), `entrée` pour choisir, `échap` pour revenir, `q` pour quitter |
| Formulaires | `entrée` champ suivant, `shift+tab` champ précédent, `échap` retour ; `haut` / `bas` changent aussi de champ, sauf dans une liste où ils déplacent le curseur |
| Produits (client) | `/` recherche, `a` ajouter au panier |
| Panier | `+` / `-` quantité, `d` retirer, `p` payer |
| Commandes (admin) | `f` filtrer par client, `entrée` détail, `s` changer le statut |
| Produits et utilisateurs (admin) | `/` recherche, `n` nouveau, `e` modifier (utilisateurs), `c` confirmer (utilisateurs), `d` supprimer (utilisateurs) |
| Partout | `ctrl+c` quitte |

## Architecture

Le code est découpé en couches, avec une règle simple : les imports vont toujours vers l'intérieur. `domain` ne dépend d'aucun autre paquet du projet, `service` ne connaît ni HTTP ni SQL, et `handler` / `repository` forment les deux bords.

```mermaid
flowchart TB
    subgraph clients [Applications TUI]
        C["cmd/client"]
        A["cmd/admin"]
        S1["SSH :2222"]
        S2["SSH :2223"]
    end

    APIC["internal/apiclient<br/>client HTTP typé"]

    C --> APIC
    A --> APIC
    S1 --> APIC
    S2 --> APIC

    subgraph server [cmd/server]
        H["internal/handler<br/>net/http, middleware, DTO"]
        SV["internal/service<br/>cas d'usage"]
        D["internal/domain<br/>entités, règles, interfaces"]
        R["internal/repository<br/>database/sql"]
        P["internal/payment<br/>local ou Stripe test"]

        H --> SV
        SV --> D
        R -.->|implémente| D
        P -.->|implémente| D
    end

    APIC -->|HTTP / JSON| H

    R --> DB[(PostgreSQL)]
    P -.->|mode stripe| ST["Stripe test"]
```

Les flèches entre paquets montrent qui dépend de qui : `repository` et `payment` implémentent des interfaces définies dans `domain`, et `service` ne les importe jamais. Le serveur est le seul processus qui touche la base ; les TUI, en terminal ou en SSH, passent toutes par l'API.

| Couche | Paquet | Peut importer | Ne doit jamais importer |
|---|---|---|---|
| Entités et contrats | `internal/domain` | la bibliothèque standard uniquement | un autre paquet du projet |
| Cas d'usage | `internal/service` | `domain` | `handler`, `repository`, `net/http`, `database/sql` |
| Livraison (HTTP) | `internal/handler` | `service`, `domain` | `repository`, `database/sql` |
| Persistance | `internal/repository` | `domain` | `service`, `handler` |
| Câblage | `cmd/server` | tout | rien |

Quelques conséquences :

- les interfaces des repositories sont dans `domain` ; `repository` les implémente sans importer autre chose, grâce aux interfaces implicites de Go
- chaque handler déclare la petite interface de service dont il a besoin, ce qui permet de le tester avec un faux service
- le câblage est manuel dans `cmd/server/main.go` : `repository.NewUserRepo(db)` → `service.NewAuthService(repo)` → `handler.NewAuthHandler(svc)`, sans conteneur d'injection
- les DTO (avec les balises `json`) sont dans `handler`, un fichier par fonctionnalité ; les entités du `domain` n'en ont pas
- `domain` définit les erreurs sentinelles (`ErrNotFound`, `ErrEmailTaken`...), `repository` traduit les erreurs SQL, `handler` les traduit en codes HTTP
- `context.Context` est le premier paramètre de chaque méthode de service et de repository

### Le paiement de bout en bout

```mermaid
sequenceDiagram
    autonumber
    actor U as Utilisateur
    participant T as TUI
    participant A as apiclient
    participant H as handler
    participant O as OrderService
    participant G as Paiement
    participant DB as PostgreSQL

    U->>T: p (payer)
    T->>A: Pay(carte)
    A->>H: POST /cart/pay + Bearer
    H->>H: middleware auth
    H->>O: Pay(userID, carte)
    O->>O: valide la carte
    O->>DB: BEGIN, verrouille et lit le panier
    O->>G: Charge(total TTC, BSK-)
    G-->>O: référence (pi_...)
    O->>DB: commande + historique
    O->>DB: panier vidé, nouveau BSK-
    O->>DB: COMMIT
    O-->>H: commande
    H-->>A: 201 + JSON
    A-->>T: reçu
    T-->>U: affichage
```

La validation de la carte se fait avant d'ouvrir la transaction. Si la carte est refusée, rien n'est écrit et l'API répond 402. Si le paiement passe mais que la commande ne peut pas être enregistrée, la transaction est annulée et le paiement remboursé avant de renvoyer l'erreur.

Deux précautions protègent l'argent. Le panier est verrouillé (`SELECT … FOR UPDATE`), donc deux paiements simultanés du même compte ne débitent qu'une fois, et un article ajouté pendant un paiement attend sa fin puis va dans le nouveau panier. Et un paiement commencé va jusqu'au bout (30 secondes au plus) même si le client se déconnecte : la commande apparaît alors dans son historique.

### Statuts d'une commande

```mermaid
stateDiagram-v2
    state "en attente" as pending
    state "payé" as paid
    state "en cours de livraison" as shipping
    state "livré" as delivered
    state "annulé" as cancelled

    [*] --> pending: commande créée par un admin
    [*] --> paid: paiement du panier
    pending --> paid
    paid --> shipping
    shipping --> delivered
    pending --> cancelled: motif obligatoire
    paid --> cancelled: motif obligatoire
    shipping --> cancelled: motif obligatoire
    delivered --> [*]
    cancelled --> [*]
```

Un paiement crée directement une commande `payé`. Les commandes créées par un administrateur commencent `en attente`. Une annulation exige un motif ; `livré` est final.

### Les TUI et le SSH

Chaque application est un modèle bubbletea (`Init` / `Update` / `View`). Un appel à l'API est une `tea.Cmd` qui renvoie un message au modèle, donc l'interface ne se bloque jamais. Les deux TUI ne parlent qu'à `internal/apiclient`.

Le serveur SSH ([wish](https://github.com/charmbracelet/wish), `internal/ssh`) est lancé par `cmd/server` : le port 2222 sert l'application client, le port 2223 l'application admin. SSH n'est qu'un transport ; l'écran de connexion de l'application reste la vraie porte. Chaque session a son propre client API, et son jeton est révoqué quand l'application se termine.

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

## Tests

```sh
make test       # go test ./... dans le conteneur
make cover      # avec la couverture
make vet        # analyse statique
```

Les tests des repositories utilisent une base séparée (`TEST_DATABASE_URL`, créée par `postgres/init-db.sh`), donc les données de développement ne sont jamais touchées. Les TUI sont testés sans terminal (`internal/tui/uitest`) et les serveurs SSH par de vraies connexions.

## Déploiement en ligne

Pour une démonstration en direct, l'application peut tourner sur un serveur derrière **Traefik** : le professeur se connecte avec `ssh -p 2222 shop.<domaine>` (client) ou `ssh -p 2223 shop.<domaine>` (admin). L'API et Mailpit passent par Traefik en HTTPS (Let's Encrypt), et Mailpit est protégé par un identifiant puisqu'il affiche tous les codes envoyés. SSH n'est pas du HTTP : Traefik ne peut pas le router par nom, donc les deux ports sont publiés directement et c'est le DNS qui donne le nom. La base n'est jamais exposée.

Fichiers : `Dockerfile.prod`, `compose.prod.yaml`, `.env.prod.example` (à copier en `.env.prod`). La marche à suivre complète est dans [docs/08-deployment.md](docs/08-deployment.md).

```sh
cp .env.prod.example .env.prod      # puis remplir les noms de domaine et les mots de passe
docker compose -f compose.prod.yaml --env-file .env.prod up -d --build
docker compose -f compose.prod.yaml --env-file .env.prod exec app server seed
```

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

Variables lues depuis `.env` (voir `.env.example`) :

| Variable | Rôle | Défaut |
|---|---|---|
| `DATABASE_URL` | DSN PostgreSQL (obligatoire) | aucun |
| `TEST_DATABASE_URL` | base utilisée par les tests | aucun |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_DB_TEST` | lues par Compose pour le service de base de données | voir `.env.example` |
| `LISTEN_ADDR` | adresse de l'API HTTP | `:8080` |
| `MAIL_PROVIDER` | `smtp` (Mailpit) ou `log` (messages dans le journal du serveur, développement uniquement) | `smtp` |
| `SMTP_ADDR`, `MAIL_FROM` | serveur de messagerie et expéditeur | `mailpit:1025`, `no-reply@shop.local` |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | administrateur créé par `make seed` | aucun |
| `SSH_CLIENT_ADDR`, `SSH_ADMIN_ADDR` | adresses d'écoute SSH | `:2222`, `:2223` |
| `SSH_HOST_KEY_PATH` | clé d'hôte SSH, créée au premier démarrage | `.ssh/shell_shop_ed25519` |
| `PAYMENT_PROVIDER` | `local` ou `stripe` (mode test) | `local` |
| `STRIPE_SECRET_KEY` | clé secrète de test Stripe (`sk_test_...`), obligatoire avec `stripe` | aucun |

Les programmes `client` et `admin` acceptent `-api <url>` (défaut `http://localhost:8080`, le serveur qui tourne dans le même conteneur).

| Port de la machine | Service |
|---|---|
| 8081 | API HTTP (port 8080 du conteneur) |
| 2222 / 2223 | SSH : application client / application admin |
| 8026 | Interface web de Mailpit |
| 1026 | SMTP de Mailpit |
| 5433 | PostgreSQL (port 5432 du conteneur) |

Si un port est déjà utilisé, changez le numéro de gauche dans `compose.yaml`.

## Choix techniques

- **Mots de passe** : PBKDF2 avec un sel par utilisateur, comparaisons en temps constant.
- **Sessions** : jetons aléatoires opaques, dont seule l'empreinte SHA-256 est stockée. La déconnexion ou une réinitialisation de mot de passe termine les sessions.
- **Codes de confirmation et de réinitialisation** : aléatoires, valables 15 minutes, stockés hachés et jamais écrits dans le journal du serveur. La connexion, « mot de passe oublié » et « renvoyer le code » ne révèlent jamais si une adresse a un compte.
- **Argent** : des centimes entiers. Une commande est une copie figée du panier au moment du paiement (nom et prix tels qu'ils étaient), donc modifier un produit plus tard ne réécrit pas l'historique. Le paiement, la création de la commande et le vidage du panier se font dans une seule transaction.
- **Carte bancaire** : validée puis jetée, jamais stockée, jamais écrite dans les journaux, jamais répétée dans une erreur.
- **Autorisations** : la commande d'un autre utilisateur répond 404, pas 403. Un administrateur ne peut ni se supprimer ni se rétrograder, le dernier administrateur est protégé, et un utilisateur qui a des commandes ne peut pas être supprimé.
- **SSH** : simple transport. Chaque session SSH a son propre client API, dont le jeton est révoqué à la fin de l'application.

Toutes les décisions et leurs raisons : [docs/02-decisions.md](docs/02-decisions.md).

## Documentation

[`docs/`](docs/README.md) (en anglais) : vue d'ensemble, décisions, architecture, modèle de domaine, contrat d'API, schéma de base de données, et la liste numérotée des tâches qui ont servi à construire le projet.

## Dépannage

- **« address already in use »** au démarrage du serveur : un autre `make run-server` tourne encore (arrêtez-le), ou un autre programme utilise 2222 / 2223 (voir les ports ci-dessus).
- **Le serveur n'atteint pas la base de données** : lancez `make ps` ; le service `database` doit être `healthy`. Après un redémarrage de la machine, relancez `make up`.
- **Pas d'e-mail de confirmation** : ouvrez <http://localhost:8026>. Dans l'application client, « Confirm my account » puis `ctrl+r` demande un nouveau code.
- **Repartir de zéro** : `docker compose down -v` (supprime la base de données de ce projet), puis `make up` et `make seed`.
