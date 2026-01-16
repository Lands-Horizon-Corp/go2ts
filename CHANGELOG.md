# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-01-16

### Added
- Initial release of go2ts
- Convert Go structs to TypeScript interface definitions
- Support for nested structs, pointers, slices, maps, and embedded structs
- Configuration options for recursion depth, export keywords, and validation tags
- Automatic JSON tag parsing and field omission handling
- Validation tag comments in generated TypeScript interfaces
- Multiple conversion functions: `Convert()`, `ConvertArray()`, `ConvertWithConfig()`
- Comprehensive example package demonstrating all features

### Features
- Converts single structs or slices of structs
- Handles nested types up to configurable depth
- Preserves JSON field names from tags
- Includes validation constraints as comments
- Automatically handles `omitempty` JSON tag
- Supports nullable types with `?` and `| null`
- Maps Go types to TypeScript types (int→number, string→string, bool→boolean, etc.)
