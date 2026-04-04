package module

// IndustryTemplate defines a pre-configured workspace setup for a business type.
type IndustryTemplate struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Modules     []string `json:"modules"` // List of module names to install
}

// GetIndustryTemplates returns all available industry templates.
func GetIndustryTemplates() []IndustryTemplate {
	return []IndustryTemplate{
		{
			Key:         "consulting",
			Label:       "Consulting Firm",
			Description: "Client management, project tracking, timesheets, and invoicing for professional services.",
			Icon:        "M21 13.255A23.931 23.931 0 0112 15c-3.183 0-6.22-.62-9-1.745M16 6V4a2 2 0 00-2-2h-4a2 2 0 00-2 2v2m4 6h.01M5 20h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z",
			Modules:     []string{"tasks", "notes", "crm", "project", "finance", "hrm"},
		},
		{
			Key:         "saas",
			Label:       "SaaS / Tech Startup",
			Description: "Customer pipeline, support tickets, marketing campaigns, and team management.",
			Icon:        "M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z",
			Modules:     []string{"tasks", "notes", "crm", "helpdesk", "marketing", "hrm", "project"},
		},
		{
			Key:         "ecommerce",
			Label:       "E-commerce / Retail",
			Description: "Inventory, suppliers, purchase orders, customer management, and marketing.",
			Icon:        "M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z",
			Modules:     []string{"tasks", "notes", "crm", "inventory", "procurement", "finance", "marketing"},
		},
		{
			Key:         "agency",
			Label:       "Creative Agency",
			Description: "Client projects, team allocation, document management, and billing.",
			Icon:        "M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01",
			Modules:     []string{"tasks", "notes", "crm", "project", "document", "finance", "hrm"},
		},
		{
			Key:         "manufacturing",
			Label:       "Manufacturing",
			Description: "Inventory, procurement, quality control, production tracking, and supplier management.",
			Icon:        "M19.428 15.428a2 2 0 00-1.022-.547l-2.387-.477a6 6 0 00-3.86.517l-.318.158a6 6 0 01-3.86.517L6.05 15.21a2 2 0 00-1.806.547M8 4h8l-1 1v5.172a2 2 0 00.586 1.414l5 5c1.26 1.26.367 3.414-1.415 3.414H4.828c-1.782 0-2.674-2.154-1.414-3.414l5-5A2 2 0 009 10.172V5L8 4z",
			Modules:     []string{"tasks", "notes", "inventory", "procurement", "project", "finance", "hrm"},
		},
		{
			Key:         "healthcare",
			Label:       "Healthcare / Clinic",
			Description: "Patient management, staff scheduling, document handling, and compliance tracking.",
			Icon:        "M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z",
			Modules:     []string{"tasks", "notes", "crm", "hrm", "document", "helpdesk"},
		},
		{
			Key:         "education",
			Label:       "School / Education",
			Description: "Student records, staff management, document handling, and project coordination.",
			Icon:        "M12 14l9-5-9-5-9 5 9 5zm0 0l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14z",
			Modules:     []string{"tasks", "notes", "hrm", "project", "document", "finance"},
		},
		{
			Key:         "nonprofit",
			Label:       "Non-Profit / NGO",
			Description: "Donor management, project tracking, volunteer coordination, and grant reporting.",
			Icon:        "M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9",
			Modules:     []string{"tasks", "notes", "crm", "project", "finance", "document", "marketing"},
		},
	}
}
