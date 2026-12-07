package app

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"os"
	"path"
)

// Exact CLI v1.3.0 templates. Never replace locally edited instructions.
var previousGuides = map[string]string{
	".agents/skills/vmcp-compose/SKILL.md":                          "5abbb8c3dc7a5dd06c1cca98bf5f2be6def82539bf3941b5f1542597ed2724f9",
	".agents/skills/vmcp-compose/references/repository-overview.md": "f2fb839c7e032bdc60398fabf22c79c600f7d4dd93eb37bfaf17d4f610865659",
	".agents/skills/vmcp-verify/SKILL.md":                           "48b05983a2c88f774547eb4223d5e4b79c9dcbbace9b148f499f0126dcb106db",
	".github/copilot-instructions.md":                               "50bc542fcfcc9dd7dda672e363318d0fab4dff3e60ae3df51f9413a8f5a8ec97",
	"AGENT.md":                                                      "44177ccd63257a67392a54fddafdd4f174d70d623a4fb8a00c76f3912b0a80bd",
	"AGENTS.md":                                                     "d475bfbe1ea9b705695ab5b6437b674d029708128871b106c84fdd8f7dd3ecc6",
	"CLAUDE.md":                                                     "be5ea9b91615855e0b47fc8fa11ea3355254a8550576a0778656f8f2ae9e1c9a",
}

func replaceGuide(root *os.Root, file string, data []byte) error {
	old, err := root.ReadFile(file)
	if err != nil {
		return err
	}
	if !knownGuide(file, old) {
		return fmt.Errorf("%s changed during update", file)
	}
	info, err := root.Lstat(file)
	if err != nil {
		return err
	}
	tmp := path.Join(path.Dir(file), ".vmcp-"+rand.Text())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, file)
}
func knownGuide(file string, data []byte) bool {
	return previousGuides[file] == fmt.Sprintf("%x", sha256.Sum256(data))
}
