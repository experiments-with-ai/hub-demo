package harnesslint

import (
	"os"
	"path/filepath"
)

var (
	fsReadFile  = os.ReadFile
	fsReadDir   = os.ReadDir
	fsStat      = os.Stat
	fsWriteFile = os.WriteFile
	fsWalkDir   = filepath.WalkDir
	fsRel       = filepath.Rel
)
