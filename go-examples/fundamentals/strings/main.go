// ============================================
// STRINGS IN GO - COMPLETE GUIDE
// ============================================
// Everything about strings from basics to advanced

package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

/*
WHAT IS A STRING?
-----------------
In Go, a string is a read-only slice of bytes. Strings are immutable,
meaning once created, they cannot be modified. Under the hood, a string
is a sequence of bytes that represent UTF-8 encoded Unicode characters.

Structure:
type string struct {
    ptr unsafe.Pointer  // pointer to underlying byte array
    len int            // length in bytes
}
*/

// ============================================
// 1. STRING BASICS
// ============================================

func StringBasics() {
	fmt.Println("\n=== STRING BASICS ===")

	// String declaration
	var s1 string = "Hello, World!"  // Explicit type
	s2 := "Go Programming"           // Type inference
	var s3 string                    // Zero value is empty string ""

	fmt.Printf("s1: %q\n", s1)
	fmt.Printf("s2: %q\n", s2)
	fmt.Printf("s3: %q (empty)\n", s3)
	fmt.Printf("s3 == \"\": %v\n", s3 == "")

	// Raw string literals (backticks)
	raw := `This is a raw string.
It can span multiple lines.
Special characters like \n \t don't work.
But they are useful for regex, JSON, etc.`

	fmt.Println("\nRaw string:")
	fmt.Println(raw)

	// String literals with special characters
	special := "Line 1\nLine 2\tTabbed\n\"Quoted\""
	fmt.Println("\nSpecial characters:")
	fmt.Println(special)
}

// ============================================
// 2. STRING LENGTH AND INDEXING
// ============================================

func StringLengthAndIndexing() {
	fmt.Println("\n=== STRING LENGTH AND INDEXING ===")

	s := "Hello, 世界" // Mix of ASCII and Unicode

	// Length in bytes (NOT characters!)
	fmt.Printf("String: %s\n", s)
	fmt.Printf("Length in bytes: %d\n", len(s))

	// Length in runes (Unicode code points / characters)
	runeCount := utf8.RuneCountInString(s)
	fmt.Printf("Length in runes: %d\n", runeCount)

	// Indexing - returns byte at index
	fmt.Println("\nByte indexing:")
	for i := 0; i < len(s); i++ {
		fmt.Printf("Index %d: byte=0x%x (%d) char=%c\n",
			i, s[i], s[i], s[i])
	}

	// Rune iteration
	fmt.Println("\nRune iteration:")
	for i, r := range s {
		fmt.Printf("Index %d: rune=U+%04X (%c) size=%d bytes\n",
			i, r, r, utf8.RuneLen(r))
	}

	// IMPORTANT: Indexing gives bytes, not characters!
	// For multi-byte characters, use rune iteration
}

// ============================================
// 3. STRING CONCATENATION
// ============================================

func StringConcatenation() {
	fmt.Println("\n=== STRING CONCATENATION ===")

	// Method 1: Using + operator (simple but inefficient for many strings)
	s1 := "Hello"
	s2 := "World"
	result1 := s1 + " " + s2
	fmt.Printf("Using +: %s\n", result1)

	// Method 2: Using fmt.Sprintf (convenient but slower)
	result2 := fmt.Sprintf("%s %s!", s1, s2)
	fmt.Printf("Using Sprintf: %s\n", result2)

	// Method 3: Using strings.Join (good for slices)
	words := []string{"Go", "is", "awesome"}
	result3 := strings.Join(words, " ")
	fmt.Printf("Using Join: %s\n", result3)

	// Method 4: Using strings.Builder (BEST for multiple concatenations)
	var builder strings.Builder

	builder.WriteString("This ")
	builder.WriteString("is ")
	builder.WriteString("efficient ")
	builder.WriteString("concatenation")

	result4 := builder.String()
	fmt.Printf("Using Builder: %s\n", result4)

	// Performance demonstration
	fmt.Println("\nBuilder capacity management:")
	var b strings.Builder
	b.Grow(100) // Pre-allocate 100 bytes
	fmt.Printf("Capacity: %d\n", b.Cap())

	b.WriteString("Hello")
	fmt.Printf("After write - Len: %d, Cap: %d\n", b.Len(), b.Cap())
}

// ============================================
// 4. STRING COMPARISON
// ============================================

func StringComparison() {
	fmt.Println("\n=== STRING COMPARISON ===")

	s1 := "apple"
	s2 := "banana"
	s3 := "apple"

	// Equality
	fmt.Printf("%s == %s: %v\n", s1, s2, s1 == s2)
	fmt.Printf("%s == %s: %v\n", s1, s3, s1 == s3)

	// Lexicographical comparison
	fmt.Printf("%s < %s: %v\n", s1, s2, s1 < s2)
	fmt.Printf("%s > %s: %v\n", s2, s1, s2 > s1)

	// Using strings.Compare (returns -1, 0, or 1)
	cmp := strings.Compare(s1, s2)
	fmt.Printf("Compare(%s, %s) = %d\n", s1, s2, cmp)

	// Case-insensitive comparison
	str1 := "Hello"
	str2 := "hello"
	equal := strings.EqualFold(str1, str2)
	fmt.Printf("EqualFold(%s, %s) = %v\n", str1, str2, equal)

	// Contains, HasPrefix, HasSuffix
	text := "Hello, World!"
	fmt.Printf("\nContains 'World': %v\n", strings.Contains(text, "World"))
	fmt.Printf("HasPrefix 'Hello': %v\n", strings.HasPrefix(text, "Hello"))
	fmt.Printf("HasSuffix '!': %v\n", strings.HasSuffix(text, "!"))
}

// ============================================
// 5. STRING SEARCHING
// ============================================

func StringSearching() {
	fmt.Println("\n=== STRING SEARCHING ===")

	text := "Go is great. Go is powerful. Go is fun!"

	// Index - first occurrence
	index := strings.Index(text, "Go")
	fmt.Printf("First 'Go' at index: %d\n", index)

	// LastIndex - last occurrence
	lastIndex := strings.LastIndex(text, "Go")
	fmt.Printf("Last 'Go' at index: %d\n", lastIndex)

	// IndexAny - first occurrence of any character
	vowelIndex := strings.IndexAny(text, "aeiou")
	fmt.Printf("First vowel at index: %d (%c)\n", vowelIndex, text[vowelIndex])

	// IndexFunc - first character satisfying function
	digitIndex := strings.IndexFunc(text, func(r rune) bool {
		return unicode.IsDigit(r)
	})
	fmt.Printf("First digit at index: %d\n", digitIndex)

	// Count occurrences
	count := strings.Count(text, "Go")
	fmt.Printf("'Go' appears %d times\n", count)

	// Count overlapping
	overlapping := "aaa"
	countA := strings.Count(overlapping, "aa")
	fmt.Printf("'aa' in 'aaa': %d (non-overlapping)\n", countA)
}

// ============================================
// 6. STRING MANIPULATION
// ============================================

func StringManipulation() {
	fmt.Println("\n=== STRING MANIPULATION ===")

	text := "  Hello, World!  "

	// Trimming
	fmt.Printf("Original: %q\n", text)
	fmt.Printf("TrimSpace: %q\n", strings.TrimSpace(text))
	fmt.Printf("Trim '!': %q\n", strings.Trim(text, "! "))
	fmt.Printf("TrimLeft: %q\n", strings.TrimLeft(text, " "))
	fmt.Printf("TrimRight: %q\n", strings.TrimRight(text, "! "))
	fmt.Printf("TrimPrefix: %q\n", strings.TrimPrefix(text, "  Hello"))
	fmt.Printf("TrimSuffix: %q\n", strings.TrimSuffix(text, "!  "))

	// Case conversion
	fmt.Println("\nCase conversion:")
	str := "Hello World"
	fmt.Printf("Original: %s\n", str)
	fmt.Printf("ToUpper: %s\n", strings.ToUpper(str))
	fmt.Printf("ToLower: %s\n", strings.ToLower(str))
	fmt.Printf("Title: %s\n", strings.Title(str)) // Deprecated, use cases package

	// Replacing
	fmt.Println("\nReplacing:")
	original := "I like apples. Apples are great!"
	fmt.Printf("Original: %s\n", original)
	fmt.Printf("Replace (n=1): %s\n",
		strings.Replace(original, "apples", "oranges", 1))
	fmt.Printf("Replace (n=-1, all): %s\n",
		strings.Replace(original, "apples", "oranges", -1))
	fmt.Printf("ReplaceAll: %s\n",
		strings.ReplaceAll(original, "apples", "oranges"))

	// Repeating
	fmt.Printf("\nRepeat 'Go' 5 times: %s\n", strings.Repeat("Go", 5))
}

// ============================================
// 7. STRING SPLITTING AND JOINING
// ============================================

func StringSplittingAndJoining() {
	fmt.Println("\n=== STRING SPLITTING AND JOINING ===")

	// Split
	sentence := "Go is a powerful programming language"
	words := strings.Split(sentence, " ")
	fmt.Printf("Split: %v\n", words)

	// SplitN - limit splits
	limited := strings.SplitN(sentence, " ", 3)
	fmt.Printf("SplitN (n=3): %v\n", limited)

	// SplitAfter - keep delimiter
	csv := "a,b,c,d"
	splitAfter := strings.SplitAfter(csv, ",")
	fmt.Printf("SplitAfter: %v\n", splitAfter)

	// Fields - split on whitespace
	text := "  one   two\tthree\n  four  "
	fields := strings.Fields(text)
	fmt.Printf("Fields: %v\n", fields)

	// FieldsFunc - custom split function
	customSplit := strings.FieldsFunc("a1b2c3", func(r rune) bool {
		return unicode.IsDigit(r)
	})
	fmt.Printf("FieldsFunc (split on digits): %v\n", customSplit)

	// Join
	parts := []string{"Go", "is", "awesome"}
	joined := strings.Join(parts, " ")
	fmt.Printf("Join: %s\n", joined)
}

// ============================================
// 8. STRING CONVERSIONS
// ============================================

func StringConversions() {
	fmt.Println("\n=== STRING CONVERSIONS ===")

	// String to number
	numStr := "42"
	num, err := strconv.Atoi(numStr)
	if err == nil {
		fmt.Printf("String to int: %s -> %d\n", numStr, num)
	}

	floatStr := "3.14159"
	fnum, err := strconv.ParseFloat(floatStr, 64)
	if err == nil {
		fmt.Printf("String to float: %s -> %f\n", floatStr, fnum)
	}

	boolStr := "true"
	bval, err := strconv.ParseBool(boolStr)
	if err == nil {
		fmt.Printf("String to bool: %s -> %v\n", boolStr, bval)
	}

	// Number to string
	fmt.Println("\nNumber to string:")
	fmt.Printf("Int to string: %d -> %s\n", 42, strconv.Itoa(42))
	fmt.Printf("Float to string: %f -> %s\n", 3.14, strconv.FormatFloat(3.14, 'f', 2, 64))
	fmt.Printf("Bool to string: %v -> %s\n", true, strconv.FormatBool(true))

	// Bytes and runes
	fmt.Println("\nBytes and runes:")
	str := "Hello"

	// String to bytes
	bytes := []byte(str)
	fmt.Printf("String to bytes: %s -> %v\n", str, bytes)

	// Bytes to string
	backToStr := string(bytes)
	fmt.Printf("Bytes to string: %v -> %s\n", bytes, backToStr)

	// String to runes
	runes := []rune(str)
	fmt.Printf("String to runes: %s -> %v\n", str, runes)

	// Runes to string
	backFromRunes := string(runes)
	fmt.Printf("Runes to string: %v -> %s\n", runes, backFromRunes)

	// Unicode handling
	unicode := "你好" // "Hello" in Chinese
	fmt.Printf("\nUnicode: %s\n", unicode)
	fmt.Printf("As bytes: %v\n", []byte(unicode))
	fmt.Printf("As runes: %v\n", []rune(unicode))
}

// ============================================
// 9. STRING FORMATTING
// ============================================

func StringFormatting() {
	fmt.Println("\n=== STRING FORMATTING ===")

	// Basic formatting
	name := "Alice"
	age := 30
	height := 5.6

	fmt.Printf("Name: %s, Age: %d, Height: %.1f\n", name, age, height)

	// Different formats
	num := 255
	fmt.Printf("\nNumber %d in different formats:\n", num)
	fmt.Printf("Binary: %b\n", num)
	fmt.Printf("Octal: %o\n", num)
	fmt.Printf("Hex (lower): %x\n", num)
	fmt.Printf("Hex (upper): %X\n", num)
	fmt.Printf("Character: %c\n", num)
	fmt.Printf("Unicode: %U\n", num)

	// Padding and alignment
	fmt.Println("\nPadding and alignment:")
	fmt.Printf("|%5d|\n", 42)      // Right-aligned, width 5
	fmt.Printf("|%-5d|\n", 42)     // Left-aligned, width 5
	fmt.Printf("|%05d|\n", 42)     // Zero-padded
	fmt.Printf("|%5.2f|\n", 3.14)  // Width 5, 2 decimal places
	fmt.Printf("|%-10s|\n", "Go")  // Left-aligned string

	// Sprintf - format to string
	formatted := fmt.Sprintf("User: %s (%d years old)", name, age)
	fmt.Printf("Sprintf result: %s\n", formatted)

	// Type-agnostic formatting
	fmt.Println("\nType-agnostic:")
	fmt.Printf("Default format: %v\n", struct{ X, Y int }{1, 2})
	fmt.Printf("Go-syntax format: %#v\n", struct{ X, Y int }{1, 2})
	fmt.Printf("Type: %T\n", struct{ X, Y int }{1, 2})
}

// ============================================
// 10. REGULAR EXPRESSIONS
// ============================================

func RegularExpressions() {
	fmt.Println("\n=== REGULAR EXPRESSIONS ===")

	text := "My email is john@example.com and phone is 123-456-7890"

	// Match
	matched, _ := regexp.MatchString(`\d{3}-\d{3}-\d{4}`, text)
	fmt.Printf("Contains phone number: %v\n", matched)

	// Find
	emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	email := emailRegex.FindString(text)
	fmt.Printf("Email found: %s\n", email)

	// FindAll
	numbers := regexp.MustCompile(`\d+`)
	allNumbers := numbers.FindAllString(text, -1)
	fmt.Printf("All numbers: %v\n", allNumbers)

	// Replace
	censored := regexp.MustCompile(`\d{3}-\d{3}-\d{4}`).
		ReplaceAllString(text, "XXX-XXX-XXXX")
	fmt.Printf("Censored: %s\n", censored)

	// Submatches (capturing groups)
	dateRegex := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	date := "2025-11-18"
	matches := dateRegex.FindStringSubmatch(date)
	if len(matches) > 0 {
		fmt.Printf("\nDate parsing: %s\n", date)
		fmt.Printf("Full match: %s\n", matches[0])
		fmt.Printf("Year: %s\n", matches[1])
		fmt.Printf("Month: %s\n", matches[2])
		fmt.Printf("Day: %s\n", matches[3])
	}
}

// ============================================
// 11. UNICODE AND UTF-8
// ============================================

func UnicodeAndUTF8() {
	fmt.Println("\n=== UNICODE AND UTF-8 ===")

	// Different languages
	multilingual := "Hello 世界 مرحبا мир"
	fmt.Printf("String: %s\n", multilingual)
	fmt.Printf("Byte length: %d\n", len(multilingual))
	fmt.Printf("Rune count: %d\n", utf8.RuneCountInString(multilingual))

	// Decode runes
	fmt.Println("\nDecoding runes:")
	for i, w := 0, 0; i < len(multilingual); i += w {
		r, width := utf8.DecodeRuneInString(multilingual[i:])
		fmt.Printf("Rune: %c (U+%04X), Width: %d bytes\n", r, r, width)
		w = width
	}

	// Validate UTF-8
	validUTF8 := utf8.ValidString(multilingual)
	fmt.Printf("\nValid UTF-8: %v\n", validUTF8)

	// Invalid UTF-8
	invalid := string([]byte{0xff, 0xfe, 0xfd})
	fmt.Printf("Invalid UTF-8 string valid: %v\n", utf8.ValidString(invalid))

	// Rune properties
	fmt.Println("\nRune properties:")
	testRunes := []rune{'A', '5', ' ', '中', '!'}
	for _, r := range testRunes {
		fmt.Printf("'%c': Letter=%v, Digit=%v, Space=%v, Punct=%v\n",
			r,
			unicode.IsLetter(r),
			unicode.IsDigit(r),
			unicode.IsSpace(r),
			unicode.IsPunct(r))
	}
}

// ============================================
// 12. STRING BUILDER ADVANCED
// ============================================

func StringBuilderAdvanced() {
	fmt.Println("\n=== STRING BUILDER ADVANCED ===")

	var b strings.Builder

	// Pre-allocate for performance
	b.Grow(100)
	fmt.Printf("Initial capacity: %d\n", b.Cap())

	// Different write methods
	b.WriteString("Hello ")
	b.WriteRune('世')
	b.WriteRune('界')
	b.WriteByte('!')

	result := b.String()
	fmt.Printf("Built string: %s\n", result)
	fmt.Printf("Length: %d, Capacity: %d\n", b.Len(), b.Cap())

	// Reset builder
	b.Reset()
	fmt.Printf("After reset - Length: %d\n", b.Len())

	// Build JSON manually
	b.WriteString("{")
	b.WriteString(`"name":"John",`)
	b.WriteString(`"age":30,`)
	b.WriteString(`"active":true`)
	b.WriteString("}")

	json := b.String()
	fmt.Printf("Built JSON: %s\n", json)
}

// ============================================
// 13. PERFORMANCE COMPARISON
// ============================================

func PerformanceComparison() {
	fmt.Println("\n=== PERFORMANCE COMPARISON ===")

	iterations := 1000

	// Method 1: String concatenation with +
	// SLOW - creates new string each time
	import "time"

	start := time.Now()
	s := ""
	for i := 0; i < iterations; i++ {
		s += "x"
	}
	elapsed1 := time.Since(start)

	// Method 2: strings.Builder
	// FAST - efficient memory management
	start = time.Now()
	var b strings.Builder
	b.Grow(iterations)
	for i := 0; i < iterations; i++ {
		b.WriteString("x")
	}
	_ = b.String()
	elapsed2 := time.Since(start)

	// Method 3: Pre-allocated byte slice
	// FASTEST - for known size
	start = time.Now()
	bytes := make([]byte, 0, iterations)
	for i := 0; i < iterations; i++ {
		bytes = append(bytes, 'x')
	}
	_ = string(bytes)
	elapsed3 := time.Since(start)

	fmt.Printf("String concatenation (+): %v\n", elapsed1)
	fmt.Printf("strings.Builder: %v\n", elapsed2)
	fmt.Printf("Byte slice: %v\n", elapsed3)

	fmt.Println("\nRecommendations:")
	fmt.Println("- Use '+' for simple, one-time concatenations")
	fmt.Println("- Use strings.Builder for loops or multiple appends")
	fmt.Println("- Use byte slice when you know the exact size")
}

import "time"

// ============================================
// 14. PRACTICAL EXAMPLES
// ============================================

func PracticalExamples() {
	fmt.Println("\n=== PRACTICAL EXAMPLES ===")

	// Email validation
	email := "user@example.com"
	emailValid := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`).
		MatchString(email)
	fmt.Printf("Email '%s' valid: %v\n", email, emailValid)

	// URL parsing
	url := "https://example.com/path?key=value"
	hasHTTPS := strings.HasPrefix(url, "https://")
	domain := strings.Split(strings.TrimPrefix(url, "https://"), "/")[0]
	fmt.Printf("URL: %s\n", url)
	fmt.Printf("Uses HTTPS: %v\n", hasHTTPS)
	fmt.Printf("Domain: %s\n", domain)

	// CSV parsing (simple)
	csv := "John,Doe,30,Engineer"
	fields := strings.Split(csv, ",")
	fmt.Printf("\nCSV: %s\n", csv)
	fmt.Printf("Parsed: First=%s, Last=%s, Age=%s, Job=%s\n",
		fields[0], fields[1], fields[2], fields[3])

	// Sanitize filename
	filename := "My Document (2025).txt"
	safe := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' {
			return r
		}
		return '_'
	}, filename)
	fmt.Printf("\nOriginal filename: %s\n", filename)
	fmt.Printf("Sanitized: %s\n", safe)

	// Word count
	text := "The quick brown fox jumps over the lazy dog"
	words := strings.Fields(text)
	fmt.Printf("\nText: %s\n", text)
	fmt.Printf("Word count: %d\n", len(words))
	fmt.Printf("Character count: %d\n", len(text))
	fmt.Printf("Character count (no spaces): %d\n",
		len(strings.ReplaceAll(text, " ", "")))
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔═════════════════════════════════════════╗")
	fmt.Println("║    STRINGS IN GO - COMPLETE GUIDE       ║")
	fmt.Println("╚═════════════════════════════════════════╝")

	StringBasics()
	StringLengthAndIndexing()
	StringConcatenation()
	StringComparison()
	StringSearching()
	StringManipulation()
	StringSplittingAndJoining()
	StringConversions()
	StringFormatting()
	RegularExpressions()
	UnicodeAndUTF8()
	StringBuilderAdvanced()
	PerformanceComparison()
	PracticalExamples()

	fmt.Println("\n╔═════════════════════════════════════════╗")
	fmt.Println("║       ALL STRING EXAMPLES COMPLETE!      ║")
	fmt.Println("╚═════════════════════════════════════════╝")
}
