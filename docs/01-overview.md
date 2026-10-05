# 01 — Overview

## What we're building

A **command-line e-commerce platform**, delivered as **two separate CLI applications**:

- **client app** — browse/search products, cart, pay, view orders
- **admin app** — manage products, users, and orders

Both talk to a single **HTTP API server** (Go stdlib `net/http`, no framework). Data lives in **PostgreSQL** (via `database/sql` only). The terminal UIs are built with **Charmbracelet v2** from `charm.land` (bubbletea, bubbles, huh, lipgloss). Everything is also reachable over **SSH**.

## Points map (20 total)

| Area | Pts | Actor |
|---|---|---|
| Authentification (login, register, password reset, email confirmation code) | 1 | client |
| Recherche produit (nom, prix, description, catégorie, prix TTC) | 2 | client |
| Panier (add/update/remove qty, total TTC, livraison gratuite, lié au compte) | 2 | client |
| Paiement (carte / expiration / CVC, pas de Stripe, id `BSK-…`) | 2 | client |
| Commande (liste + statut, date, id `CMD-…`) | 2 | client |
| Gestion des commandes (changer statut, créer pour un client) | 1 | admin |
| Gestion des utilisateurs (créer / modifier / supprimer / confirmer) | 1 | admin |
| Gestion des produits (ajouter, id `PDT-…`) | 1 | admin |
| Interfaces (2 CLI séparées, `net/http`, aucun framework) | 2 | — |
| Persistence (`database/sql` seul, PostgreSQL + Docker) | 1 | — |
| Charmbracelet (bubbletea, bubbles, huh, lipgloss) | 3 | — |
| Interface SSH (client + admin, toutes les fonctionnalités) | 2 | — |

Order statuses: **en attente → payé → en cours de livraison → livré**; **annulé** (with reason) reachable from the non-terminal states.

## Glossary

| Term | Meaning |
|---|---|
| **HT** | Hors taxes — price before VAT. The canonical stored price (`price_ht_cents`). |
| **TTC** | Toutes taxes comprises — price incl. VAT. `TTC = round(HT × 1.20)`. |
| **TVA** | French VAT. Fixed **20%** (France only). |
| **Business id** | User-facing unique id: `PDT-…` products, `BSK-…` carts/paniers, `CMD-…` orders. |
| **Panier** | Cart. Exactly one active cart per user; emptied after payment. |
| **Commande** | Order. Immutable snapshot of the cart at payment time; only status changes afterwards. |
| **Livraison** | Shipping. Always free — no shipping fields anywhere. |

## Constraints headline

Allowed: Go stdlib, the Charmbracelet ecosystem (+ `wish` for SSH), a bare Postgres **driver**.
Forbidden: any web framework, router lib, ORM, or CLI framework (cobra/viper). Details in [03-architecture.md](03-architecture.md).
