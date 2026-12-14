package iam

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllProjects(t *testing.T) {
	p := &IAM{Organizations: []Organization{
		{
			Projects: []Project{{}}, // org-level project
			Folders: []Folder{
				{
					Projects: []Project{{}}, // folder-level project
					Folders: []Folder{
						{Projects: []Project{{}}}, // nested folder project
					},
				},
			},
		},
	}}

	assert.Len(t, p.AllProjects(), 3)
	assert.Len(t, p.AllFolders(), 2) // folder + nested folder
}

func TestFolderAllFolders(t *testing.T) {
	f := &Folder{Folders: []Folder{
		{Folders: []Folder{{}}},
	}}
	assert.Len(t, f.AllFolders(), 2)

	assert.Empty(t, (&Folder{}).AllFolders())
	assert.Empty(t, (&IAM{}).AllProjects())
	assert.Empty(t, (&IAM{}).AllFolders())
}
