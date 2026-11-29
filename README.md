# Advent of Code en Go

Mes solutions aux puzzles [Advent of Code](https://adventofcode.com/), écrites en Go.
Réalisé dans le cadre d'un TP à TELECOM Nancy.

## Avancement

| Année | Jour | Partie 1 | Partie 2 | Notes |
|-------|------|:--------:|:--------:|-------|
| 2023  | 2    | ✅ | ✅ | |
| 2023  | 16   | ✅ | ✅ | Propagation de faisceaux sur une grille |
| 2023  | 17   | 🚧 | 🚧 | En cours (plus court chemin pondéré) |
| 2024  | 1    | ✅ | ✅ | |
| 2025  | 1    | ✅ | ✅ | |
| 2025  | 2    | ✅ | ✅ | Partie 2 optimisée : ~50 s → ~38 ms en inversant deux boucles |
| 2025  | 3    | ✅ | ✅ | |
| 2025  | 4    | ✅ | ✅ | |
| 2025  | 5    | ✅ | ✅ | |
| 2025  | 6    | ✅ | ✅ | |
| 2025  | 7    | ✅ | ✅ | |
| 2025  | 8    | ✅ | ✅ | |
| 2025  | 9    | ✅ | ✅ | Première version naïve conservée en commentaire |
| 2025  | 10   | ✅ | 🚧 | |
| 2025  | 11   | ✅ | ✅ | Comptage de chemins dans un graphe avec mémoïsation |
| 2025  | 12   | 🚧 | 🚧 | En cours |

## Structure

```
<année>/day<N>/
  solution2.go    # résout les deux parties
  inputtest.txt   # exemple tiré de l'énoncé
_template/        # squelette pour démarrer un nouveau jour
```

Chaque `solution2.go` affiche le résultat de la partie 2 sur la première ligne,
puis celui de la partie 1.

## Lancer une solution

Prérequis : Go 1.27 ou plus récent.

Les inputs Advent of Code sont propres à chaque compte et
[ne doivent pas être redistribués](https://adventofcode.com/about) : ils ne sont donc pas
dans ce dépôt. Récupère le tien sur le site, puis :

```bash
cd 2025/day1
cp ~/Téléchargements/input.txt .   # ton input personnel
go run .
```

Les fichiers `input*.txt` (sauf `inputtest.txt`) sont ignorés par Git.
