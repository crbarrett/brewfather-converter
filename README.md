# Brewfather Converter

A small Go CLI utility to convert Brewfather recipe JSON exports into plain text documents suitable for NotebookLM ingestion.

## Features

- Reads Brewfather recipe JSON files
- Supports single recipes or arrays of recipes
- Outputs human-readable recipe text with ingredients, mash schedule, process notes, and metadata
- Writes to stdout or a file

## Usage

Build the utility:

```powershell
cd brewfather-converter
go build -o brewfather-converter.exe
```

Run it:

```powershell
.\brewfather-converter.exe -i recipe.json -o recipe.txt
```

Or print to stdout:

```powershell
.\brewfather-converter.exe -i recipe.json
```

## CLI Options

- `-input`, `-i` : Brewfather JSON recipe file path
- `-output`, `-o` : Output text file path (defaults to stdout)

## Notes

This is intended as a simple first prototype. Later iterations can add support for batch directories, Brewfather API integration, or more detailed formatting for NotebookLM.
