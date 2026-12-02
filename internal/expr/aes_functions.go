package expr

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/operators"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

const maxAESPlaintextBytes = 64 * 1024

func aesFunction(name string) cel.EnvOption {
	binding := func(args ...ref.Val) ref.Val {
		padding := "pkcs7"
		if len(args) == 4 {
			padding = string(args[3].(types.String))
		}
		key, iv, plaintext := string(args[0].(types.String)), string(args[1].(types.String)), string(args[2].(types.String))
		if !validAESLengths(len(key), len(iv), len(plaintext)) {
			return types.NewErr("%s: invalid input", name)
		}
		encrypted, err := encryptAES([]byte(key), []byte(iv), []byte(plaintext), padding)
		if err != nil {
			return types.NewErr("%s: invalid input", name)
		}
		if strings.HasSuffix(name, "Hex") {
			return types.String(hex.EncodeToString(encrypted))
		}
		return types.String(base64.StdEncoding.EncodeToString(encrypted))
	}
	return cel.Function(name,
		cel.Overload("sf_"+name, []*cel.Type{cel.StringType, cel.StringType, cel.StringType}, cel.StringType, cel.FunctionBinding(binding)),
		cel.Overload("sf_"+name+"_padding", []*cel.Type{cel.StringType, cel.StringType, cel.StringType, cel.StringType}, cel.StringType, cel.FunctionBinding(binding)))
}

func encryptAES(key, iv, plaintext []byte, padding string) ([]byte, error) {
	if !validAESLengths(len(key), len(iv), len(plaintext)) {
		return nil, fmt.Errorf("invalid input")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	pad := aes.BlockSize - len(plaintext)%aes.BlockSize
	value := byte(pad)
	switch padding {
	case "pkcs7":
	case "zero":
		pad %= aes.BlockSize
		value = 0
	default:
		return nil, fmt.Errorf("invalid padding")
	}
	padded := make([]byte, len(plaintext)+pad)
	copy(padded, plaintext)
	copy(padded[len(plaintext):], bytes.Repeat([]byte{value}, pad))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(padded, padded)
	return padded, nil
}

// Validate syntax, not the evaluated value: input/config or computed keys must
// not masquerade as credentials. CEL comprehensions can shadow global names.
func validateAESArguments(root ast.Expr) error {
	hasAES, invalid, shadowed := false, false, false
	ast.PreOrderVisit(root, ast.NewExprVisitor(func(node ast.Expr) {
		if node.Kind() == ast.ComprehensionKind {
			comp := node.AsComprehension()
			shadowed = shadowed || credentialNamespace(comp.IterVar()) || credentialNamespace(comp.IterVar2()) || credentialNamespace(comp.AccuVar())
		}
		if node.Kind() != ast.CallKind || !aesCall(node.AsCall().FunctionName()) {
			return
		}
		hasAES = true
		args := node.AsCall().Args()
		invalid = invalid || !credentialField(args[0]) || !credentialField(args[1])
	}))
	if hasAES && (invalid || shadowed) {
		return fmt.Errorf("AES key and iv must reference secret or auth fields without shadowing these namespaces")
	}
	return nil
}

func credentialNamespace(name string) bool { return name == "secret" || name == "auth" }

func credentialField(node ast.Expr) bool {
	selected := false
	for {
		switch node.Kind() {
		case ast.IdentKind:
			return selected && credentialNamespace(node.AsIdent())
		case ast.SelectKind:
			if node.AsSelect().IsTestOnly() {
				return false
			}
			selected = true
			node = node.AsSelect().Operand()
		case ast.CallKind:
			call := node.AsCall()
			if call.FunctionName() != operators.Index || len(call.Args()) != 2 {
				return false
			}
			index := call.Args()[1]
			if index.Kind() != ast.LiteralKind {
				return false
			}
			if _, ok := index.AsLiteral().(types.String); !ok {
				return false
			}
			selected = true
			node = call.Args()[0]
		default:
			return false
		}
	}
}

func aesCall(name string) bool { return name == "aesCBCEncryptHex" || name == "aesCBCEncryptBase64" }

func validAESLengths(key, iv, plaintext int) bool {
	return (key == 16 || key == 24 || key == 32) && iv == aes.BlockSize && plaintext <= maxAESPlaintextBytes
}
