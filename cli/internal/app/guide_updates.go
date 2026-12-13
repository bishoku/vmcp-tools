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

var v14Guides = map[string]string{
	".agents/skills/vmcp-compose/SKILL.md":                          "fa048fc74d0cbeaeb0b5e131ddc77b3c5deab45955c7c7ebf7e83f0fc50c427d",
	".agents/skills/vmcp-compose/references/repository-overview.md": "f2fb839c7e032bdc60398fabf22c79c600f7d4dd93eb37bfaf17d4f610865659",
	".agents/skills/vmcp-sdk/SKILL.md":                              "bf8c90d4557db904cdc595eaff740043143488816a779c46a7689e8da6c10af1",
	".agents/skills/vmcp-verify/SKILL.md":                           "04bd81c8c75c4af4fb96553e0fe3905a410cf28ce9b7e667930358643d136931",
	".github/copilot-instructions.md":                               "8a6f194646e92a3e8a28c9fc1bca3bb4d040a67a34cf36ab02643a90052467cb",
	"AGENT.md":                                                      "23d53ad7ae341799688250572de86d8d01a5dcb5a3491e71e7e341a79d21d775",
	"AGENTS.md":                                                     "60be5f794a5f6a1a97115c85f98ddd52696f7f619f9d9885cbece650e4b54a4c",
	"CLAUDE.md":                                                     "0100852995f4ae7eeda3149b06b1725178e5dc5cc3a8ac24e8a4c7519b669918",
}

// Exact CLI v2.0.1 files changed by the documentation refresh.
var v201Guides = map[string]string{
	".agents/skills/vmcp-compose/SKILL.md":                          "b588f1001108a438f46929f8152c58b739a5c59958a223bc69594a4555817253",
	".agents/skills/vmcp-compose/references/repository-overview.md": "015fb414ffbb4c1f480e58756292d9c2366d2ff65ffb2a45ed00811a59b06256",
	".agents/skills/vmcp-sdk/SKILL.md":                              "611a36a8e3e58f31c8756f6d0576aa81036bb502cc4a1609ea93e49417587163",
	".agents/skills/vmcp-verify/SKILL.md":                           "238ddef7d3ae33006f443a99ddaa1f11b717fba066c4002ff8c4a7921ea1c9e4",
	".agents/skills/vmcp-verify/references/native-tests.md":         "fa38b8f442f2a96ea13bd011e4b78b80506993540d9263346d5ff1cee9291104",
	".agents/skills/vmcp-verify/references/wasm-mocks.md":           "a020056007d94d9ea662136c3dcfe114c088284c2ebf3a4a078fe9ce43ac5cde",
	".github/copilot-instructions.md":                               "df08a094810bdef6c56b0bf848c20805b704feabe5c3546344ed898a9d7528d8",
	"AGENT.md":                                                      "0223d0cd7d6607c54fed4002b3291752985fe5e999bf4d82cf09bede6d92f43f",
	"AGENTS.md":                                                     "2160e5f1a1c7aff3655fe7655e5b85217287019f7c2e5aba37ca7ea74f1d5a4e",
	"CLAUDE.md":                                                     "40cd884324203d162780d66dbd28b4289d8f2a5cd2214000ee14613ebbc3f991",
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
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	// Initial CLI v2 verification guide.
	if file == ".agents/skills/vmcp-verify/SKILL.md" && digest == "ff28ed17edd0153cd1edd1af82dc9cf8e297c0ac147706066715e196d925857b" {
		return true
	}
	return previousGuides[file] == digest || v14Guides[file] == digest || v201Guides[file] == digest
}
