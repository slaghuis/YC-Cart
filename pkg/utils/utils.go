package utils

import (
    "encoding/json"
//    "strings"
//    "strconv"
)

// serializeRules converts []uint into a string for storage
func SerializeRules(rules []uint) string {
    // Option 1: JSON
    b, _ := json.Marshal(rules)
    return string(b)

    // Option 2: comma-separated string
    // parts := make([]string, len(rules))
    // for i, r := range rules {
    //     parts[i] = strconv.FormatUint(uint64(r), 10)
    // }
    // return strings.Join(parts, ",")
}

// parseRules converts stored string back into []uint
func ParseRules(s string) []uint {
    // Option 1: JSON
    var rules []uint
    _ = json.Unmarshal([]byte(s), &rules)
    return rules

    // Option 2: comma-separated string
    // if s == "" {
    //     return nil
    // }
    // parts := strings.Split(s, ",")
    // rules := make([]uint, 0, len(parts))
    // for _, p := range parts {
    //     if val, err := strconv.ParseUint(p, 10, 64); err == nil {
    //         rules = append(rules, uint(val))
    //     }
    // }
    // return rules
}
