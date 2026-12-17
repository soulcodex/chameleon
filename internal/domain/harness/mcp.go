package harness

// MCPRegistry is the ordered portable registry of declared MCP servers.
type MCPRegistry struct {
	Servers []MCPServer
}

// MCPTransport identifies a supported portable MCP transport.
type MCPTransport string

// Supported portable MCP transports.
const (
	MCPTransportStdio MCPTransport = "stdio"
	MCPTransportHTTP  MCPTransport = "streamable-http"
)

// MCPServer is one portable MCP declaration. ID is empty only for an id-less
// standalone import. Cwd, Environment, URL, Headers and Auth preserve the
// disjoint stdio and streamable-http placement from the schema.
type MCPServer struct {
	ID               PortableID
	Transport        MCPTransport
	Enabled          bool
	Command          []string
	WorkingDirectory MCPWorkingDirectory
	Environment      map[string]MCPValue
	URL              string
	Headers          map[string]MCPValue
	Auth             MCPAuth
}

// MCPWorkingDirectoryKind distinguishes omitted cwd from root and relative intent.
type MCPWorkingDirectoryKind string

// Supported MCP working-directory intents.
const (
	MCPWorkingDirectoryOmitted  MCPWorkingDirectoryKind = ""
	MCPWorkingDirectoryRoot     MCPWorkingDirectoryKind = "root"
	MCPWorkingDirectoryRelative MCPWorkingDirectoryKind = "relative"
)

// MCPWorkingDirectory preserves omitted cwd separately from the root "." and relative paths.
type MCPWorkingDirectory struct {
	Kind MCPWorkingDirectoryKind
	Path RelativePath
}

// MCPValueKind distinguishes structured environment refs from explicit literals.
type MCPValueKind string

// Supported MCP environment and nonsecret header value kinds.
const (
	MCPValueEnvironment MCPValueKind = "env"
	MCPValueLiteral     MCPValueKind = "literal"
)

// MCPValue is one environment reference with optional prefix or explicit
// nonsecret literal. Literal values are never secret-bearing credentials.
type MCPValue struct {
	Kind    MCPValueKind
	Env     string
	Prefix  string
	Literal string
}

// MCPEnvRef is one credential-bearing environment reference with optional prefix.
type MCPEnvRef struct {
	Env    string
	Prefix string
}

// MCPAuthMode distinguishes absent auth from explicit oauth, headers and none intent.
type MCPAuthMode string

// Supported remote auth intents.
const (
	MCPAuthAbsent  MCPAuthMode = ""
	MCPAuthOAuth   MCPAuthMode = "oauth"
	MCPAuthHeaders MCPAuthMode = "headers"
	MCPAuthNone    MCPAuthMode = "none"
)

// MCPAuth carries remote auth intent. Headers is populated only for headers mode.
type MCPAuth struct {
	Mode    MCPAuthMode
	Headers map[string]MCPEnvRef
}

// DefaultMCPRegistry returns the empty ordered MCP registry.
func DefaultMCPRegistry() MCPRegistry {
	return MCPRegistry{Servers: make([]MCPServer, 0)}
}
