# go2ts

Convert Go structs to TypeScript interfaces automatically.

## Installation

```bash
go get github.com/Lands-Horizon-Corp/go2ts
```

## Quick Start

### Example 1: Single Struct

```go
user := User{}
ts := go2ts.Convert(user)
fmt.Println(ts)
```

**Output:**
```typescript
export interface User {
  id: number // required
  name: string // required,min=3
  email?: string | null // email
  address: Address
  tags?: string[]
  metadata: Record<string, any>
  created_at: string
  updated_at?: string | null
  settings: UserSettings
}

export interface Address {
  street: string // required
  city: string // required
  zip?: string | null
  country: AddressCountry
}

export interface UserSettings {
  theme: string
  language: string
  notifications: UserSettingsNotifications
}

export interface AddressCountry {
  name: string
  code: string
}

export interface UserSettingsNotifications {
  email: boolean
  push: boolean
  sms: boolean
}
```

### Example 2: Multiple Structs

```go
all := []interface{}{User{}, Address{}, Product{}}
ts := go2ts.Convert(all)
fmt.Println(ts)
```

**Output:**
```typescript
export interface User {
  id: number // required
  name: string // required,min=3
  email?: string | null // email
  address: Address
  tags?: string[]
  metadata: Record<string, any>
  created_at: string
  updated_at?: string | null
  settings: UserSettings
}

export interface Address {
  street: string // required
  city: string // required
  zip?: string | null
  country: AddressCountry
}

export interface Product {
  id: number
  created_at: string
  name: string
  price: number
  description?: string | null
}

export interface UserSettings {
  theme: string
  language: string
  notifications: UserSettingsNotifications
}

export interface AddressCountry {
  name: string
  code: string
}

export interface UserSettingsNotifications {
  email: boolean
  push: boolean
  sms: boolean
}
```

### Example 3: Custom Config (Depth Limit)

```go
config := go2ts.DefaultConfig()
config.MaxDepth = 1
ts := go2ts.ConvertWithConfig(User{}, config)
fmt.Println(ts)
```

**Output:**
```typescript
export interface User {
  id: number // required
  name: string // required,min=3
  email?: string | null // email
  address: Address
  tags?: string[]
  metadata: Record<string, any>
  created_at: string
  updated_at?: string | null
  settings: UserSettings
}

export interface Address {
  street: string // required
  city: string // required
  zip?: string | null
  country: any
}

export interface UserSettings {
  theme: string
  language: string
  notifications: any
}
```

## Features

- Convert single structs, slices, or arrays
- Automatic nested struct conversion
- Respects JSON tags and `omitempty`
- Includes validation tags as comments
- Handles pointers, slices, maps, and embedded structs
- Configurable recursion depth

## Run Examples

```bash
cd exmaple
go run exmaple.go
```

## License

MIT
