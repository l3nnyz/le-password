package config

import (
	"flag"
	"fmt"
	"strings"
)

type optionGroup struct {
	title string
	names []string
}

type usageExample struct {
	command     string
	description string
}

var optionGroups = []optionGroup{
	{"Longueur et quantité", []string{"l", "n"}},
	{"Jeu de caractères", []string{"no-symbols", "symbols", "no-lower", "no-upper", "no-digits", "digits", "no-ambiguous", "exclude", "hex", "base32", "base64"}},
	{"Règles de génération", []string{"min-lower", "min-upper", "min-digits", "min-symbols", "start-letter", "no-repeat"}},
	{"Mise en forme", []string{"group", "sep", "prefix", "suffix"}},
	{"Sortie", []string{"json", "csv", "export", "force", "clip"}},
	{"Interface", []string{"openui"}},
}

var usageExamples = []usageExample{
	{"le-password.exe", "un mot de passe de 16 caractères"},
	{"le-password.exe -l 32 -n 5", "cinq mots de passe de 32 caractères"},
	{"le-password.exe -no-symbols -no-ambiguous", "lettres et chiffres sans 0 O o 1 l I"},
	{"le-password.exe -digits -l 6", "code PIN à six chiffres"},
	{"le-password.exe -group 4 -l 16", "groupes de quatre caractères séparés par des tirets"},
	{"le-password.exe -min-digits 6 -min-symbols 2 -l 20", "au moins six chiffres et deux symboles"},
	{"le-password.exe -start-letter -no-repeat", "commence par une lettre, sans caractère répété"},
	{"le-password.exe -prefix \"PRJ-\" -suffix \"_2026\"", "texte fixe autour du mot de passe"},
	{"le-password.exe -hex -l 32", "clé hexadécimale de 32 caractères"},
	{"le-password.exe -n 20 -csv -export mdp.csv", "vingt mots de passe exportés au format CSV"},
	{"le-password.exe -clip", "copie un mot de passe sans l'afficher"},
	{"le-password.exe -openui -l 24", "interface interactive, longueur préremplie à 24"},
}

func printUsage() {
	output := flag.CommandLine.Output()
	fmt.Fprintln(output, "le-password : générateur de mots de passe aléatoires (BCryptGenRandom, Windows CNG)")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Utilisation :")
	fmt.Fprintln(output, "  le-password.exe [options]")

	labelWidth := longestOptionLabel()
	for _, group := range optionGroups {
		fmt.Fprintln(output)
		fmt.Fprintln(output, group.title+" :")
		for _, name := range group.names {
			option := flag.Lookup(name)
			fmt.Fprintf(output, "  %-*s  %s\n", labelWidth, optionLabel(option), optionDescription(option))
		}
	}

	exampleWidth := longestExample()
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Exemples :")
	for _, example := range usageExamples {
		fmt.Fprintf(output, "  %-*s  %s\n", exampleWidth, example.command, example.description)
	}
}

func optionLabel(option *flag.Flag) string {
	argument, _ := flag.UnquoteUsage(option)
	if argument == "" {
		return "-" + option.Name
	}
	return "-" + option.Name + " " + argument
}

func optionDescription(option *flag.Flag) string {
	_, description := flag.UnquoteUsage(option)
	hasDefault := option.DefValue != "" && option.DefValue != "false" && option.DefValue != "0"
	if hasDefault {
		return description + " (défaut : " + option.DefValue + ")"
	}
	return description
}

func longestOptionLabel() int {
	longest := 0
	for _, group := range optionGroups {
		for _, name := range group.names {
			longest = max(longest, len(optionLabel(flag.Lookup(name))))
		}
	}
	return longest
}

func longestExample() int {
	longest := 0
	for _, example := range usageExamples {
		longest = max(longest, len(strings.TrimSpace(example.command)))
	}
	return longest
}
