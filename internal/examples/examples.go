package examples

type Example struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Content     string `json:"content,omitempty"`
}

var catalog = []Example{
	{
		ID:          "control-catalog-basic",
		Title:       "Basic Control Catalog",
		Description: "A minimal ControlCatalog with access control and audit controls",
		Type:        "ControlCatalog",
		Content: `title: Basic Security Controls
metadata:
  id: basic-security-controls
  type: ControlCatalog
  gemara-version: v0.5.0
  description: A minimal set of security controls for demonstration
  draft: true
  author:
    id: gemara-playground
    name: gemara-playground
    type: Software
groups:
  - id: access-control
    title: Access Control
    description: Controls for managing access to systems and data
  - id: audit
    title: Audit and Accountability
    description: Controls for logging and monitoring system activity
controls:
  - id: ac-01
    title: Authentication Policy
    group: access-control
    objective: Ensure all users authenticate before accessing system resources
    state: Draft
    assessment-requirements:
      - id: ac-01.01
        text: The system MUST require authentication for all user sessions
        applicability:
          - all-systems
        state: Draft
      - id: ac-01.02
        text: The system MUST support multi-factor authentication
        applicability:
          - production-systems
        state: Draft
  - id: au-01
    title: Audit Logging
    group: audit
    objective: Maintain comprehensive audit logs of security-relevant events
    state: Draft
    assessment-requirements:
      - id: au-01.01
        text: The system MUST log all authentication attempts
        applicability:
          - all-systems
        state: Draft
`,
	},
	{
		ID:          "guidance-catalog-basic",
		Title:       "Basic Guidance Catalog",
		Description: "A minimal GuidanceCatalog with security best practices",
		Type:        "GuidanceCatalog",
		Content: `title: Security Best Practices
type: Standard
metadata:
  id: security-best-practices
  type: GuidanceCatalog
  gemara-version: v0.5.0
  description: High-level security guidance for software development teams
  draft: true
  author:
    id: gemara-playground
    name: gemara-playground
    type: Software
groups:
  - id: identity
    title: Identity and Access
    description: Guidance for identity management and access control
  - id: data-protection
    title: Data Protection
    description: Guidance for protecting sensitive data
guidelines:
  - id: gl-01
    title: Principle of Least Privilege
    group: identity
    objective: Grant users only the minimum permissions required for their role
    state: Draft
    applicability:
      - all-systems
    recommendations:
      - Review access permissions quarterly
      - Use role-based access control where possible
    rationale:
      importance: Limiting permissions reduces the blast radius of compromised accounts
      goals:
        - Minimize attack surface
        - Reduce insider threat risk
    statements:
      - id: gl-01.s1
        title: Default Deny
        text: Access SHOULD be denied by default and granted only when explicitly authorized
  - id: gl-02
    title: Encryption at Rest
    group: data-protection
    objective: Protect stored data using encryption
    state: Draft
    applicability:
      - databases
      - file-storage
    recommendations:
      - Use AES-256 or equivalent symmetric encryption
      - Rotate encryption keys annually
    rationale:
      importance: Encryption at rest prevents data exposure from physical theft or unauthorized storage access
      goals:
        - Protect confidentiality of stored data
        - Meet regulatory compliance requirements
`,
	},
	{
		ID:          "control-catalog-network",
		Title:       "Network Security Controls",
		Description: "Controls for network segmentation and traffic filtering",
		Type:        "ControlCatalog",
		Content: `title: Network Security Controls
metadata:
  id: network-security-controls
  type: ControlCatalog
  gemara-version: v0.5.0
  description: Controls for securing network infrastructure and communications
  draft: true
  author:
    id: gemara-playground
    name: gemara-playground
    type: Software
groups:
  - id: network-segmentation
    title: Network Segmentation
    description: Controls for isolating network zones and limiting lateral movement
  - id: traffic-filtering
    title: Traffic Filtering
    description: Controls for inspecting and filtering network traffic
controls:
  - id: ns-01
    title: Zone Isolation
    group: network-segmentation
    objective: Separate production, staging, and development environments into isolated network zones
    state: Draft
    assessment-requirements:
      - id: ns-01.01
        text: Production networks MUST be isolated from development and staging networks
        applicability:
          - cloud-infrastructure
          - on-premises
        state: Draft
      - id: ns-01.02
        text: Cross-zone traffic MUST pass through a firewall or security gateway
        applicability:
          - cloud-infrastructure
          - on-premises
        state: Draft
  - id: tf-01
    title: Ingress Filtering
    group: traffic-filtering
    objective: Filter all inbound traffic to allow only expected protocols and sources
    state: Draft
    assessment-requirements:
      - id: tf-01.01
        text: All ingress traffic MUST be filtered by a stateful firewall
        applicability:
          - public-facing-services
        state: Draft
`,
	},
}

func List() []Example {
	summaries := make([]Example, len(catalog))
	for i, ex := range catalog {
		summaries[i] = Example{
			ID:          ex.ID,
			Title:       ex.Title,
			Description: ex.Description,
			Type:        ex.Type,
		}
	}
	return summaries
}

func Get(id string) *Example {
	for _, ex := range catalog {
		if ex.ID == id {
			return &ex
		}
	}
	return nil
}
