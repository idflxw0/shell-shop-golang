Créer une plaetforme d'achat e-commerce dédiée aux clients sur interface en ligne de commande.

# Fonctionnalités

## Authentification (1 point)

En tant qu'utilisateur, je dois pouvoir me connecter avec un email et un mot de passe, m'inscrire avec un email et
un mot de passe, réinitialiser mon mot de passe sans être connecté à partir de mon adresse email et pouvoir
confirmer mon inscription via un code de confirmation unique et aléatoire.

## Recherche d'un produit (2 points)

En tant qu'utilisateur, je dois être capable de pouvoir chercher un produit sur la plateforme via son nom, son prix,
sa description, sa catégorie ou son prix TTC.

## Ajout d'un produit au panier (2 points)

En tant qu'utilisateur, je dois être capable de pouvoir ajouter un ou plusieurs produits dans mon panier, pouvoir
modifier ou supprimer la quantité d'un ou plusieurs produits, et afficher le total TTC (les frais de livraisons sont
toujours gratuits).

Le panier est toujours mis à jour et créé en lien avec un compte utilisateur.

## Paiement (2 points)

En tant qu'utilisateur, je dois être capable de payer un panier sauvegardé. Je dois pouvoir entrer mes informations
bancaire tel que mon numéro de carte, la date d'expiration et le CVC. Il n'est pas attendu de se brancher à Stripe
pour cette partie. Un panier contient également un identifiant métier (BSK-1KH8E7)

## Commande (2 points)

En tant qu'utilisateur, je dois pouvoir afficher mes commandes ainsi que son statut (en attente, payé, en cours de
livraison, livré, annulé avec la raison). Une commande contient, en plus des produits du panier, la date et un
identifiant métier unique (CMD-1F2S8B)

## Gestion des commandes (1 point)

En tant qu'administrateur, je dois pouvoir gérer les commandes, notamment pouvoir changer son statut. Un
administrateur peut créer une commande pour le compte de n'importe quel client en liant un ou plusieurs produits
et un utilisateur à une commande.

## Gestion des utilisateurs (1 point)

En tant qu'administrateur, je dois pouvoir gérer les utilisateurs, notamment pouvoir en créer, modifier, supprimer et
confirmer un compte.

# Gestion des produits (1 point)

En tant qu'administrateur, je dois pouvoir ajouter un produit. En plus des propriétés d'un produit, un identifiant
métier doit être généré (PDT-7D2K8N)

## Interfaces (2 points)

L'application client est une application en ligne de commande.


L'application d'aministration est une application en ligne de commande séparée de l'application client.

La communication doit se faire via un serveur HTTP en utilisant le module net/http, sans aucun frameworks.

# Persistence des données (1 points)

La persistence des données doit se faire via l'utilisation du module database/sql, sans aucun autre framework
et doit utiliser une base de données PostgreSQL (via un conteneur Docker) ou SQLite.

## Charmbracelet (3 points)

Utiliser charm.land et les composants (bubbletea, bubbles, huh, lipgloss) pour concevoir les interfaces clients
(utilisateur, administrateur) pour la création d'une interface réactive et vivante.

## Interface SSH (2 points)

Utilisation d'un client SSH, en plus des clients terminal, pour la partie client et administrateur afin d'accéder à
l'ensemble des fonctionnalités mentionnées ci-dessus.

## Pénalités

```
Le code écrit n'est pas maîtrisé ou ne peut pas être expliqué
Utilisation abusive de l'intelligence artificielle
Utilisation de frameworks en dehors de Charmbracelet
Non-respect des fonctionnalités
Dépassement du temps imparti lors de la soutenance
Livrable absent sur MyGES
Livrable sous la forme d'un lien Git et pas d'une archive compressée au format ZIP
Participation inégale des membres du groupes à la soutenance et/ou au développement du code
```

