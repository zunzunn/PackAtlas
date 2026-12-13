package main

import (
	"testing"

	"github.com/zunzunn/PackAtlas/internal/inventory"
)

func TestFilterInventoryByManagerAndName(t *testing.T) {
	result := inventory.Result{Packages: []inventory.Package{
		{Manager: "npm", Name: "typescript"}, {Manager: "npm", Name: "eslint"}, {Manager: "pip", Name: "typescript"},
	}, Warnings: []inventory.Warning{{Manager: "npm", Message: "failed"}, {Manager: "pip", Message: "failed"}}}
	filtered := filterInventory(result, "npm", "type")
	if len(filtered.Packages) != 1 || filtered.Packages[0].Name != "typescript" || len(filtered.Warnings) != 1 || filtered.Warnings[0].Manager != "npm" {
		t.Fatalf("filtered=%#v", filtered)
	}
}
