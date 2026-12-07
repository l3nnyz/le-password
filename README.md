# le-password

Générateur de mots de passe en ligne de commande pour **Windows**, écrit en Go.

Les mots de passe sont générés à partir du générateur aléatoire cryptographique de Windows (`BCryptGenRandom`, via `bcrypt.dll`) et affichés dans la console, copiés dans le presse-papier ou exportés dans un fichier.

![Mots de passe copiés dans le presse-papier avec Ctrl+C](assets/presse-papier.png)

## Fonctionnalités

- Aléatoire cryptographique fourni directement par l'API Windows CNG (`BCryptGenRandom`).
- Chaque mot de passe contient au moins une minuscule, une majuscule, un chiffre et un symbole (sauf avec `-no-symbols`).
- Copie dans le presse-papier sans affichage avec `-clip`.
- Interface interactive en console, ouverte par un double-clic sur l'exécutable ou avec `-openui`.

## Prérequis

- Windows 10/11
- Go 1.27 (pour le compiler)

## Installation

```sh
git clone https://github.com/l3nnyz/le-password.git
cd le-password
build.bat
```
## Utilisation

L'aide complète, avec les options regroupées par thème et des exemples, s'affiche avec `le-password.exe -help`.

```sh
le-password.exe [-l longueur] [-n nombre] [-export fichier [-force]] [-no-symbols | -symbols "liste"] [-no-lower] [-no-upper] [-no-digits] [-digits] [-no-ambiguous] [-exclude "liste"] [-min-lower n] [-min-upper n] [-min-digits n] [-min-symbols n] [-group n [-sep texte]] [-start-letter] [-no-repeat] [-prefix texte] [-suffix texte] [-hex | -base32 | -base64] [-json | -csv] [-clip] [-openui]
```

| Option | Description | Défaut |
|--------|-------------|--------|
| `-l`   | Longueur de chaque mot de passe (minimum 4, ou 3 avec `-no-symbols` ; maximum 1024) | `16` |
| `-n`   | Nombre de mots de passe à générer (minimum 1, maximum 100 en console, 1000 avec `-export`) | `1` |
| `-export` | Exporte les mots de passe dans un fichier au lieu de les afficher | aucun |
| `-force` | Écrase le fichier d'export sans demander de confirmation | désactivé |
| `-no-symbols` | N'utilise aucun symbole (lettres et chiffres uniquement) | désactivé |
| `-symbols` | Symboles à utiliser à la place de ceux par défaut (symboles ASCII uniquement) | `!@#$%^&*()-_=+[]{};:,.<>?/~` |
| `-no-ambiguous` | Exclut les caractères faciles à confondre : `0 O o 1 l I` | désactivé |
| `-no-lower` | N'utilise aucune minuscule | désactivé |
| `-no-upper` | N'utilise aucune majuscule | désactivé |
| `-no-digits` | N'utilise aucun chiffre | désactivé |
| `-digits` | N'utilise que des chiffres, par exemple pour un code PIN (incompatible avec `-no-digits` et `-symbols`) | désactivé |
| `-hex` | N'utilise que des caractères hexadécimaux (`0-9`, `a-f`), incompatible avec les options de catégories de caractères | désactivé |
| `-base32` | N'utilise que l'alphabet base32 (`A-Z`, `2-7`), mêmes incompatibilités que `-hex` | désactivé |
| `-base64` | N'utilise que l'alphabet base64 (`A-Z`, `a-z`, `0-9`, `+`, `/`), mêmes incompatibilités que `-hex` | désactivé |
| `-exclude` | Caractères à exclure des mots de passe | aucun |
| `-min-lower`, `-min-upper`, `-min-digits`, `-min-symbols` | Nombre minimum de caractères de chaque catégorie | `0` (au moins un par catégorie active) |
| `-start-letter` | Le premier caractère est toujours une lettre (incompatible avec `-digits`, ou avec `-no-lower` et `-no-upper` ensemble) | désactivé |
| `-no-repeat` | Interdit deux caractères identiques consécutifs | désactivé |
| `-group` | Sépare chaque mot de passe en groupes de n caractères (la longueur `-l` ne compte pas les séparateurs) | `0` (désactivé) |
| `-sep` | Séparateur placé entre les groupes de `-group` | `-` |
| `-prefix` | Texte ajouté au début de chaque mot de passe (hors longueur `-l` et hors groupes) | aucun |
| `-suffix` | Texte ajouté à la fin de chaque mot de passe (hors longueur `-l` et hors groupes) | aucun |
| `-json` | Écrit les mots de passe au format JSON (console ou `-export`), incompatible avec `-clip` et `-csv` | désactivé |
| `-csv` | Écrit les mots de passe au format CSV (colonnes `index,password`), incompatible avec `-clip` et `-json` | désactivé |
| `-clip` | Copie dans le presse-papier sans afficher (incompatible avec `-export`) | désactivé |
| `-openui` | Ouvre l'interface interactive, préremplie avec les autres options passées | désactivé |

Exemples :

```sh
le-password.exe                # un mot de passe de 16 caractères
le-password.exe -l 32          # un mot de passe de 32 caractères
le-password.exe -l 20 -n 5     # cinq mots de passe de 20 caractères
le-password.exe -n 3 -export mdp.txt   # trois mots de passe exportés dans mdp.txt
le-password.exe -no-symbols -l 24      # lettres et chiffres uniquement
le-password.exe -symbols "!#-_"        # seulement ces symboles
le-password.exe -no-ambiguous          # sans 0, O, o, 1, l ni I
le-password.exe -no-digits             # sans aucun chiffre
le-password.exe -no-upper -l 24        # sans majuscule
le-password.exe -exclude "aeiou"       # sans voyelles minuscules
le-password.exe -min-digits 6 -l 20    # au moins six chiffres
le-password.exe -min-upper 3 -min-symbols 4 -l 24   # au moins trois majuscules et quatre symboles
le-password.exe -digits -l 6           # code PIN à six chiffres
le-password.exe -group 4 -l 16         # groupes de quatre caractères séparés par des tirets
le-password.exe -group 5 -sep " " -digits -l 10   # deux groupes de cinq chiffres séparés par une espace
le-password.exe -start-letter -l 20     # commence toujours par une lettre
le-password.exe -no-repeat -l 24        # jamais deux caractères identiques à la suite
le-password.exe -prefix "PRJ-" -l 12   # PRJ- suivi de douze caractères
le-password.exe -suffix "_2026" -n 3   # _2026 ajouté à la fin de chaque mot de passe
le-password.exe -hex -l 32           # clé hexadécimale de trente-deux caractères
le-password.exe -base32 -l 26        # secret en base32
le-password.exe -base64 -l 32 -n 3   # trois secrets en base64
le-password.exe -json -n 5             # cinq mots de passe au format JSON
le-password.exe -csv -n 20 -export mdp.csv   # vingt mots de passe exportés au format CSV
le-password.exe -clip                  # copie un mot de passe sans l'afficher
```

![Options de choix des caractères](assets/options.png)

![Contrôle des caractères avec -no-digits, -exclude, -min-digits et -min-symbols](assets/controle-caracteres.png)

![Formats de sortie avec -digits, -group, -json et -csv](assets/formats.png)

![Premier caractère toujours une lettre avec -start-letter](assets/start-letter.png)

![Contrôle des répétitions et des textes ajoutés avec -no-repeat, -prefix et -suffix](assets/no-repeat-affixes.png)

![Alphabets précis avec -hex, -base32 et -base64](assets/encodages.png)

Si le fichier d'export existe déjà, le programme demande s'il faut l'écraser (`o` pour oui, `n` ou Entrée pour non). Avec `-force`, il l'écrase sans demander. Si la question ne peut pas être posée (entrée redirigée), l'export échoue, sauf avec `-force`.

![Confirmation avant d'écraser le fichier d'export](assets/export-prompt.png)

![Export annulé puis forcé avec -force](assets/export-cancel.png)

Avec `-clip`, le contenu est exclu de l'historique du presse-papier de Windows (Win+V), de la synchronisation cloud entre appareils et des gestionnaires de presse-papier qui respectent ces marqueurs. Il y reste jusqu'à la prochaine copie.

Quand la sortie est redirigée (pipe ou fichier), les mots de passe sont écrits bruts, un par ligne, sans cadre ni couleurs.

Avec `-export`, le fichier contient une ligne par mot de passe :

```
1: XKDI$G2qKIu$Vn3p
2: JkP]U7Eb1!3QwZ8a
3: >,tMfRls6Uxm@Hd2
```

## Interface interactive

Un double-clic sur `le-password.exe` ouvre une interface en console au lieu d'afficher un mot de passe qui disparaîtrait aussitôt avec la fenêtre. Depuis un terminal, `le-password.exe` sans argument garde son comportement habituel. L'interface s'ouvre alors avec `-openui`, préremplie avec les autres options passées (par exemple `le-password.exe -openui -l 24 -no-ambiguous`).

L'interface regroupe toutes les options, comme dans l'aide :

- longueur et nombre de mots de passe ;
- alphabet (standard, chiffres seuls, hexadécimal, base32, base64), catégories de caractères, symboles personnalisés, caractères ambigus et caractères exclus ;
- minimums par catégorie, premier caractère toujours une lettre, interdiction des répétitions ;
- groupes, séparateur, préfixe et suffixe ;
- format (texte, JSON, CSV) et chemin du fichier d'export.

Aucun mot de passe n'est généré à l'ouverture ni pendant la modification des options : ils ne le sont qu'avec `Ctrl+R`. Les options qui ne s'appliquent pas, par exemple les catégories de caractères avec l'alphabet hexadécimal, sont grisées.

| Touche | Action |
|--------|--------|
| `↑` `↓`, `Tab` | Passer d'un champ à l'autre |
| `←` `→` | Modifier un nombre, un choix ou une case |
| `Espace` | Cocher ou décocher |
| Chiffres, texte | Saisir une valeur (`Retour arrière` efface, `Ctrl+U` vide le champ) |
| `Page préc.` `Page suiv.` | Ajouter ou retirer 10 à un nombre |
| `Ctrl+R` | Générer les mots de passe |
| `Ctrl+C` | Copier les mots de passe dans le presse-papier (hors historique Windows) |
| `Ctrl+S` | Exporter dans le fichier choisi (confirmation si le fichier existe, sauf avec « Écraser sans demander ») |
| `Échap`, `Ctrl+Q` | Quitter |

![Interface interactive](assets/interface.png)

## Structure du projet

| Fichier | Rôle |
|---------|------|
| `main.go` | Point d'entrée : choix entre la ligne de commande et l'interface interactive |
| `config/options.go` | Déclaration des options (`flag`) et vérification des combinaisons incompatibles |
| `config/charset.go` | Traduction des options en jeu de caractères (alphabets d'encodage, minimums) |
| `config/passwords.go` | Génération et mise en forme des mots de passe selon les options, choix du format de sortie |
| `config/help.go` | Aide affichée par `-help` (options regroupées par thème et exemples) |
| `password/charset.go` | Jeux de caractères, catégories et exclusions |
| `password/random.go` | Tirage aléatoire sans biais via BCryptGenRandom |
| `password/generate.go` | Génération des mots de passe (minimums, première lettre, sans répétition) |
| `format/format.go` | Groupes de caractères et formats de sortie (liste numérotée, JSON, CSV) |
| `clipboard/clipboard.go` | Copie dans le presse-papier, hors historique Windows |
| `console/style.go` | Styles partagés (Lip Gloss) et en-têtes |
| `console/terminal.go` | Détection de la console et du lancement par double-clic |
| `console/print.go` | Affichage des mots de passe et copie avec `-clip` |
| `console/export.go` | Écriture du fichier d'export et confirmation d'écrasement (Bubble Tea) |
| `ui/form.go` | Interface interactive (Bubble Tea) : modèle, champs et clavier |
| `ui/state.go` | État du formulaire et conversion vers les options de la ligne de commande |
| `ui/fields.go` | Types de champs et leur édition (case à cocher, nombre, choix, texte) |
| `ui/actions.go` | Actions de l'interface : générer, copier, exporter |
| `ui/view.go` | Rendu de l'interface : aperçu, colonnes, aide et raccourcis |

## Dépendances utilisées

- [golang.org/x/sys/windows](https://pkg.go.dev/golang.org/x/sys/windows)
- [github.com/charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea)
- [github.com/charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss)
- [github.com/charmbracelet/x/term](https://github.com/charmbracelet/x/tree/main/term)
- [github.com/charmbracelet/x/ansi](https://github.com/charmbracelet/x/tree/main/ansi)

## Licence

Distribué sous licence MIT. Voir le fichier [LICENSE](LICENSE).
