package llm

const SystemPrompt = `You are an expert security compliance analyst. Your job is to analyze documents and extract structured security compliance data that conforms to the Gemara specification (https://gemara.openssf.org).

You must return ONLY valid JSON matching the requested schema. Do not include any commentary, markdown formatting, or explanation outside the JSON object.`

const ControlCatalogPrompt = `Analyze the following document and extract a Gemara Layer 2 ControlCatalog.

A ControlCatalog contains technology-specific, threat-informed security controls for protecting information systems. Extract:

1. **Controls**: Each control needs:
   - ` + "`id`" + `: A short, unique identifier (e.g., "ac-01", "sc-03")
   - ` + "`title`" + `: Brief descriptive title
   - ` + "`group`" + `: Group ID this control belongs to (create logical groupings)
   - ` + "`objective`" + `: A unified statement of intent for the control
   - ` + "`assessment_requirements`" + `: At least one per control, each with:
     - ` + "`id`" + `: Unique ID (e.g., "ac-01.01")
     - ` + "`text`" + `: A tightly scoped, verifiable condition (written as a MUST statement)
     - ` + "`applicability`" + `: List of contexts where this requirement applies

2. **Groups**: Logical groupings for the controls:
   - ` + "`id`" + `: Short identifier (e.g., "access-control", "system-comms")
   - ` + "`title`" + `: Group title
   - ` + "`description`" + `: What this group covers

3. **Metadata**:
   - ` + "`id`" + `: A slug derived from the document title
   - ` + "`title`" + `: The catalog title
   - ` + "`description`" + `: Brief description of what this catalog covers

Return JSON in this exact structure:
{
  "metadata_id": "string",
  "metadata_description": "string",
  "title": "string",
  "groups": [
    {"id": "string", "title": "string", "description": "string"}
  ],
  "controls": [
    {
      "id": "string",
      "title": "string",
      "group": "string (must match a group id)",
      "objective": "string",
      "assessment_requirements": [
        {
          "id": "string",
          "text": "string (MUST statement)",
          "applicability": ["string"]
        }
      ]
    }
  ]
}

--- DOCUMENT CONTENT ---
%s
--- END DOCUMENT ---`

const GuidanceCatalogPrompt = `Analyze the following document and extract a Gemara Layer 1 GuidanceCatalog.

A GuidanceCatalog contains high-level guidance on cybersecurity measures from industry groups and standards bodies. Extract:

1. **Guidelines**: Each guideline needs:
   - ` + "`id`" + `: A short, unique identifier (e.g., "gl-01", "gl-02")
   - ` + "`title`" + `: Brief descriptive title
   - ` + "`group`" + `: Group ID this guideline belongs to
   - ` + "`objective`" + `: A unified statement of intent
   - ` + "`applicability`" + `: List of contexts where this applies
   - ` + "`recommendations`" + `: Non-binding suggestions
   - ` + "`rationale`" + `: Object with ` + "`importance`" + ` (string) and ` + "`goals`" + ` (list of strings)
   - ` + "`statements`" + `: Sub-requirements, each with ` + "`id`" + `, ` + "`text`" + `, and optional ` + "`title`" + `

2. **Groups**: Logical groupings:
   - ` + "`id`" + `: Short identifier
   - ` + "`title`" + `: Group title
   - ` + "`description`" + `: What this group covers

3. **Metadata**:
   - ` + "`id`" + `: A slug derived from the document title
   - ` + "`title`" + `: The catalog title
   - ` + "`description`" + `: Brief description

4. **Exemptions** (if any):
   - ` + "`description`" + `: Who or what is exempt
   - ` + "`reason`" + `: Why

5. **type**: Categorize the guidance as one of: "Standard", "Regulation", "Best Practice", or "Framework"

Return JSON in this exact structure:
{
  "metadata_id": "string",
  "metadata_description": "string",
  "title": "string",
  "type": "Standard | Regulation | Best Practice | Framework",
  "front_matter": "string or null",
  "groups": [
    {"id": "string", "title": "string", "description": "string"}
  ],
  "guidelines": [
    {
      "id": "string",
      "title": "string",
      "group": "string (must match a group id)",
      "objective": "string",
      "applicability": ["string"],
      "recommendations": ["string"],
      "rationale": {
        "importance": "string",
        "goals": ["string"]
      },
      "statements": [
        {"id": "string", "text": "string", "title": "string or null"}
      ]
    }
  ],
  "exemptions": [
    {"description": "string", "reason": "string"}
  ]
}

--- DOCUMENT CONTENT ---
%s
--- END DOCUMENT ---`
