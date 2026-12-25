package catalog

import "strings"

// Wildcard is the name covering every permission, and the last part of "<service>.*" and
// "<service>.<resource>.*".
const Wildcard = "*"

// IsWildcard reports whether name covers several permissions.
func IsWildcard(name string) bool { return name == Wildcard || strings.HasSuffix(name, "."+Wildcard) }

// Match returns the permissions covered by name, a permission or a wildcard, sorted; none when it is unknown.
func Match(name string) []Permission {
	if !IsWildcard(name) {
		if p, ok := Get(name); ok {
			return []Permission{p}
		}
		return nil
	}
	prefix := strings.TrimSuffix(name, Wildcard)
	if strings.Contains(prefix, Wildcard) || strings.Count(prefix, ".") > 2 {
		return nil
	}
	var out []Permission
	for _, p := range All() {
		if strings.HasPrefix(p.Name, prefix) {
			out = append(out, p)
		}
	}
	return out
}

// Covering returns the names whose Match contains the permission name: itself and its wildcards.
func Covering(name string) []string {
	parts := strings.SplitN(name, ".", 3)
	if len(parts) != 3 {
		return []string{name}
	}
	return []string{name, parts[0] + "." + parts[1] + "." + Wildcard, parts[0] + "." + Wildcard, Wildcard}
}
