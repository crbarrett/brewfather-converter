package main

import (
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "io"
    "os"
    "sort"
    "strings"
)

type Recipe struct {
    Name                string        `json:"name"`
    Version             string        `json:"version"`
    Style               *Style        `json:"style,omitempty"`
    BatchSize           float64       `json:"batchSize,omitempty"`
    BoilSize            float64       `json:"boilSize,omitempty"`
    BoilTime            float64       `json:"boilTime,omitempty"`
    BoilGravity         float64       `json:"boilGravity,omitempty"`
    OG                  float64       `json:"og,omitempty"`
    FG                  float64       `json:"fg,omitempty"`
    ABV                 float64       `json:"abv,omitempty"`
    IBU                 float64       `json:"ibu,omitempty"`
    Color               float64       `json:"color,omitempty"`
    BrewhouseEfficiency float64       `json:"brewhouseEfficiency,omitempty"`
    Efficiency          float64       `json:"efficiency,omitempty"`
    Notes               string        `json:"notes,omitempty"`
    Instructions        string        `json:"instructions,omitempty"`
    MashNotes           string        `json:"mashNotes,omitempty"`
    CreatedAt           string        `json:"createdAt,omitempty"`
    Fermentables        []Fermentable `json:"fermentables,omitempty"`
    Hops                []Hop         `json:"hops,omitempty"`
    Yeasts              []Yeast       `json:"yeasts,omitempty"`
    Miscs               []Misc        `json:"miscs,omitempty"`
    Waters              []Water       `json:"waters,omitempty"`
    Mashes              []Mash        `json:"mashes,omitempty"`
    MashSteps           []Mash        `json:"mashSteps,omitempty"`
}

type Style struct {
    Name     string `json:"name,omitempty"`
    Category string `json:"category,omitempty"`
    Style    string `json:"styleLetter,omitempty"`
}

type Fermentable struct {
    Name       string  `json:"name,omitempty"`
    Type       string  `json:"type,omitempty"`
    Amount     float64 `json:"amount,omitempty"`
    AmountUnit string  `json:"amountUnit,omitempty"`
    Color      float64 `json:"color,omitempty"`
    Origin     string  `json:"origin,omitempty"`
    Potential  float64 `json:"potential,omitempty"`
}

type Hop struct {
    Name       string  `json:"name,omitempty"`
    Amount     float64 `json:"amount,omitempty"`
    AmountUnit string  `json:"amountUnit,omitempty"`
    Alpha      float64 `json:"alpha,omitempty"`
    Use        string  `json:"use,omitempty"`
    Time       float64 `json:"time,omitempty"`
    Form       string  `json:"form,omitempty"`
    Origin     string  `json:"origin,omitempty"`
}

type Yeast struct {
    Name     string  `json:"name,omitempty"`
    Type     string  `json:"type,omitempty"`
    Form     string  `json:"form,omitempty"`
    Amount   float64 `json:"amount,omitempty"`
    AmountUnit string `json:"amountUnit,omitempty"`
    Attenuation float64 `json:"attenuation,omitempty"`
}

type Misc struct {
    Name       string  `json:"name,omitempty"`
    Type       string  `json:"type,omitempty"`
    Amount     float64 `json:"amount,omitempty"`
    AmountUnit string  `json:"amountUnit,omitempty"`
    Time       float64 `json:"time,omitempty"`
    Use        string  `json:"use,omitempty"`
    Notes      string  `json:"notes,omitempty"`
}

type Water struct {
    Name  string  `json:"name,omitempty"`
    Amount float64 `json:"amount,omitempty"`
    AmountUnit string `json:"amountUnit,omitempty"`
    Notes string `json:"notes,omitempty"`
}

type Mash struct {
    Name  string `json:"name,omitempty"`
    Steps []Step `json:"steps,omitempty"`
}

type Step struct {
    Name     string  `json:"name,omitempty"`
    Type     string  `json:"type,omitempty"`
    StepTime float64 `json:"stepTime,omitempty"`
    Temp     float64 `json:"temperature,omitempty"`
    TempUnit string  `json:"temperatureUnit,omitempty"`
    Notes    string  `json:"notes,omitempty"`
}

func main() {
    inputPath := flag.String("input", "", "Path to Brewfather JSON recipe file")
    outputPath := flag.String("output", "", "Path for generated text output (defaults to stdout)")
    flag.StringVar(inputPath, "i", "", "Path to Brewfather JSON recipe file")
    flag.StringVar(outputPath, "o", "", "Path for generated text output (defaults to stdout)")
    flag.Parse()

    if *inputPath == "" {
        exitWithError(errors.New("missing input file path; use -input or -i"))
    }

    data, err := os.ReadFile(*inputPath)
    if err != nil {
        exitWithError(fmt.Errorf("unable to read input file: %w", err))
    }

    recipes, err := parseRecipes(data)
    if err != nil {
        exitWithError(fmt.Errorf("unable to parse Brewfather JSON: %w", err))
    }

    text := buildTextOutput(recipes)

    if *outputPath == "" {
        _, err = io.WriteString(os.Stdout, text)
    } else {
        err = os.WriteFile(*outputPath, []byte(text), 0o644)
    }
    if err != nil {
        exitWithError(fmt.Errorf("unable to write output: %w", err))
    }
}

func parseRecipes(data []byte) ([]Recipe, error) {
    var raw json.RawMessage
    if err := json.Unmarshal(data, &raw); err != nil {
        return nil, err
    }

    if len(raw) == 0 {
        return nil, errors.New("input JSON is empty")
    }

    var recipeList []Recipe
    if err := json.Unmarshal(raw, &recipeList); err == nil {
        return recipeList, nil
    }

    var recipe Recipe
    if err := json.Unmarshal(raw, &recipe); err == nil {
        return []Recipe{recipe}, nil
    }

    return nil, errors.New("JSON is not a recognized Brewfather recipe object or array")
}

func buildTextOutput(recipes []Recipe) string {
    var lines []string
    for idx, recipe := range recipes {
        if idx > 0 {
            lines = append(lines, strings.Repeat("=", 72), "")
        }
        lines = append(lines, formatRecipe(recipe)...)
    }
    return strings.Join(lines, "\n")
}

func formatRecipe(recipe Recipe) []string {
    lines := []string{
        fmt.Sprintf("Recipe: %s", recipe.Name),
        fmt.Sprintf("Version: %s", recipe.Version),
    }

    if recipe.Style != nil {
        styleParts := []string{}
        if recipe.Style.Category != "" {
            styleParts = append(styleParts, recipe.Style.Category)
        }
        if recipe.Style.Name != "" {
            styleParts = append(styleParts, recipe.Style.Name)
        }
        if len(styleParts) > 0 {
            lines = append(lines, fmt.Sprintf("Style: %s", strings.Join(styleParts, " - ")))
        }
    }

    if recipe.BatchSize > 0 {
        lines = append(lines, fmt.Sprintf("Batch Size: %.2f L", recipe.BatchSize))
    }
    if recipe.BoilSize > 0 {
        lines = append(lines, fmt.Sprintf("Boil Size: %.2f L", recipe.BoilSize))
    }
    if recipe.BoilTime > 0 {
        lines = append(lines, fmt.Sprintf("Boil Time: %.0f min", recipe.BoilTime))
    }
    if recipe.OG > 0 {
        lines = append(lines, fmt.Sprintf("OG: %.3f", recipe.OG))
    }
    if recipe.FG > 0 {
        lines = append(lines, fmt.Sprintf("FG: %.3f", recipe.FG))
    }
    if recipe.ABV > 0 {
        lines = append(lines, fmt.Sprintf("ABV: %.1f%%", recipe.ABV))
    }
    if recipe.IBU > 0 {
        lines = append(lines, fmt.Sprintf("IBU: %.1f", recipe.IBU))
    }
    if recipe.Color > 0 {
        lines = append(lines, fmt.Sprintf("SRM/EBC: %.1f", recipe.Color))
    }
    if recipe.BrewhouseEfficiency > 0 {
        lines = append(lines, fmt.Sprintf("Efficiency: %.1f%%", recipe.BrewhouseEfficiency))
    }
    if recipe.CreatedAt != "" {
        lines = append(lines, fmt.Sprintf("Created: %s", recipe.CreatedAt))
    }

    lines = append(lines, "",
        "Ingredients:",
    )

    if len(recipe.Fermentables) > 0 {
        lines = append(lines, "  Fermentables:")
        for _, f := range recipe.Fermentables {
            lines = append(lines, fmt.Sprintf("    - %s: %.2f %s%s", f.Name, f.Amount, f.AmountUnit, optionalString(f.Origin, " from ")))
        }
    }

    if len(recipe.Hops) > 0 {
        lines = append(lines, "  Hops:")
        hops := append([]Hop(nil), recipe.Hops...)
        sort.SliceStable(hops, func(i, j int) bool {
            return hops[i].Time > hops[j].Time
        })
        for _, h := range hops {
            lines = append(lines, fmt.Sprintf("    - %s: %.2f %s, %s at %.0f min%s", h.Name, h.Amount, h.AmountUnit, h.Use, h.Time, optionalString(alphaNote(h.Alpha), "")))
        }
    }

    if len(recipe.Yeasts) > 0 {
        lines = append(lines, "  Yeast:")
        for _, y := range recipe.Yeasts {
            lines = append(lines, fmt.Sprintf("    - %s (%s, %s) %s", y.Name, y.Type, y.Form, optionalString(amountNote(y.Amount, y.AmountUnit), "")))
        }
    }

    if len(recipe.Miscs) > 0 {
        lines = append(lines, "  Miscellaneous:")
        for _, m := range recipe.Miscs {
            lines = append(lines, fmt.Sprintf("    - %s: %.2f %s%s%s", m.Name, m.Amount, m.AmountUnit, optionalString(m.Use, " "), optionalString(m.Notes, " - ")))
        }
    }

    if len(recipe.Waters) > 0 {
        lines = append(lines, "  Water:")
        for _, w := range recipe.Waters {
            lines = append(lines, fmt.Sprintf("    - %s: %.2f %s%s", w.Name, w.Amount, w.AmountUnit, optionalString(w.Notes, " - ")))
        }
    }

    mashSections := recipe.Mashes
    if len(mashSections) == 0 {
        mashSections = recipe.MashSteps
    }
    if len(mashSections) > 0 {
        lines = append(lines, "",
            "Mash Schedule:",
        )
        for _, mash := range mashSections {
            if mash.Name != "" {
                lines = append(lines, fmt.Sprintf("  - %s", mash.Name))
            }
            for _, step := range mash.Steps {
                lines = append(lines, fmt.Sprintf("      * %s: %.0f min at %.1f %s%s", step.NameOrType(), step.StepTime, step.Temp, step.TempUnit, optionalString(step.Notes, " - ")))
            }
        }
    }

    if recipe.Instructions != "" {
        lines = append(lines, "",
            "Brewing Instructions:",
            recipe.Instructions,
        )
    }
    if recipe.MashNotes != "" {
        lines = append(lines, "",
            "Mash Notes:",
            recipe.MashNotes,
        )
    }
    if recipe.Notes != "" {
        lines = append(lines, "",
            "Recipe Notes:",
            recipe.Notes,
        )
    }

    return lines
}

func optionalString(value, prefix string) string {
    if value == "" {
        return ""
    }
    return prefix + value
}

func alphaNote(alpha float64) string {
    if alpha <= 0 {
        return ""
    }
    return fmt.Sprintf(" (%.1f%% alpha)", alpha)
}

func amountNote(amount float64, unit string) string {
    if amount <= 0 {
        return ""
    }
    return fmt.Sprintf("%.2f %s", amount, unit)
}

func (s Step) NameOrType() string {
    if s.Name != "" {
        return s.Name
    }
    if s.Type != "" {
        return s.Type
    }
    return "Step"
}

func exitWithError(err error) {
    fmt.Fprintln(os.Stderr, "Error:", err)
    os.Exit(1)
}
