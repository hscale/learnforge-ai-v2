#!/usr/bin/env python3
"""Seed realistic mock data for BPMS CRM module via GraphQL API."""

import json
import urllib.request
import urllib.error
import sys

API = "http://localhost:9090"
EMAIL = "demo@bpms.dev"
PASSWORD = "Demo1234!"

# ── Auth ────────────────────────────────────────────────────────

def gql(query, variables=None, token=None):
    body = json.dumps({"query": query, "variables": variables or {}}).encode()
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(f"{API}/graphql", body, headers)
    try:
        with urllib.request.urlopen(req) as resp:
            data = json.loads(resp.read())
            if "errors" in data:
                print(f"  GQL error: {data['errors'][0]['message']}")
                return None
            return data.get("data")
    except urllib.error.HTTPError as e:
        print(f"  HTTP {e.code}: {e.read().decode()[:200]}")
        return None

def login():
    # Step 1: get login token
    d = gql('mutation($email:String!,$password:String!){getLoginTokenFromCredentials(email:$email,password:$password){loginToken{token}}}',
            {"email": EMAIL, "password": PASSWORD})
    if not d:
        sys.exit("Login failed at step 1")
    lt = d["getLoginTokenFromCredentials"]["loginToken"]["token"]
    # Step 2: exchange for access token
    d = gql('mutation($loginToken:String!){getAccessTokensFromLoginToken(loginToken:$loginToken){tokens{accessToken{token} refreshToken{token}}}}',
            {"loginToken": lt})
    if not d:
        sys.exit("Login failed at step 2")
    return d["getAccessTokensFromLoginToken"]["tokens"]["accessToken"]["token"]

def create(token, singular, data):
    cap = singular[0].upper() + singular[1:]
    mutation = f'mutation($data: {cap}CreateInput!) {{ create{cap}(data: $data) {{ id }} }}'
    result = gql(mutation, {"data": data}, token)
    if result:
        # Response is the record directly: {"id": "...", ...}
        if "id" in result:
            return result["id"]
        # Or wrapped: {"createCompany": {"id": "..."}}
        key = f"create{cap}"
        if key in result:
            return result[key]["id"]
    return None

def meta_gql(query, variables=None, token=None):
    body = json.dumps({"query": query, "variables": variables or {}}).encode()
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(f"{API}/metadata", body, headers)
    try:
        with urllib.request.urlopen(req) as resp:
            data = json.loads(resp.read())
            if "errors" in data:
                return None
            return data.get("data")
    except urllib.error.HTTPError:
        return None

def check_module_installed(token, module_name):
    """Check if a module is installed by querying for one of its objects."""
    d = meta_gql('{ objects { edges { node { id moduleName } } } }', token=token)
    if d and "objects" in d:
        for edge in d["objects"].get("edges", []):
            if edge.get("node", {}).get("moduleName") == module_name:
                return True
    return False

def get_member_id(token):
    """Get the first member ID for audit field seeding."""
    d = gql('{ member { edges { node { id } } } }', token=token)
    if d and "member" in d:
        edges = d["member"].get("edges", [])
        if edges:
            return edges[0]["node"]["id"]
    return None

# ── Data ────────────────────────────────────────────────────────

COMPANIES = [
    {"name": "Acme Corp", "domainName": "acme.com", "addressCity": "San Francisco", "addressCountry": "USA", "addressStreet1": "100 Market St", "addressState": "CA", "addressPostcode": "94105", "employees": 250, "annualRecurringRevenue": 12000000, "idealCustomerProfile": True},
    {"name": "TechVision AI", "domainName": "techvision.ai", "addressCity": "New York", "addressCountry": "USA", "addressStreet1": "350 5th Ave", "addressState": "NY", "addressPostcode": "10118", "employees": 85, "annualRecurringRevenue": 4500000, "idealCustomerProfile": True},
    {"name": "CloudStack Inc", "domainName": "cloudstack.io", "addressCity": "Austin", "addressCountry": "USA", "addressStreet1": "200 Congress Ave", "addressState": "TX", "addressPostcode": "73301", "employees": 120, "annualRecurringRevenue": 8200000, "idealCustomerProfile": True},
    {"name": "DataFlow Systems", "domainName": "dataflow.dev", "addressCity": "Seattle", "addressCountry": "USA", "addressStreet1": "400 Pine St", "addressState": "WA", "addressPostcode": "98101", "employees": 65, "annualRecurringRevenue": 3100000, "idealCustomerProfile": False},
    {"name": "GreenLeaf Energy", "domainName": "greenleaf.energy", "addressCity": "Denver", "addressCountry": "USA", "addressStreet1": "1600 Broadway", "addressState": "CO", "addressPostcode": "80202", "employees": 180, "annualRecurringRevenue": 15000000, "idealCustomerProfile": True},
    {"name": "Nexus Financial", "domainName": "nexusfinancial.com", "addressCity": "Chicago", "addressCountry": "USA", "addressStreet1": "233 S Wacker Dr", "addressState": "IL", "addressPostcode": "60606", "employees": 420, "annualRecurringRevenue": 28000000, "idealCustomerProfile": True},
    {"name": "PixelForge Studio", "domainName": "pixelforge.co", "addressCity": "Los Angeles", "addressCountry": "USA", "addressStreet1": "6060 Center Dr", "addressState": "CA", "addressPostcode": "90045", "employees": 35, "annualRecurringRevenue": 1800000, "idealCustomerProfile": False},
    {"name": "Orbital Dynamics", "domainName": "orbital.space", "addressCity": "Houston", "addressCountry": "USA", "addressStreet1": "2101 NASA Pkwy", "addressState": "TX", "addressPostcode": "77058", "employees": 310, "annualRecurringRevenue": 42000000, "idealCustomerProfile": True},
    {"name": "SwiftLogistics", "domainName": "swiftlogistics.com", "addressCity": "Atlanta", "addressCountry": "USA", "addressStreet1": "191 Peachtree St", "addressState": "GA", "addressPostcode": "30303", "employees": 200, "annualRecurringRevenue": 9500000, "idealCustomerProfile": False},
    {"name": "MediCore Health", "domainName": "medicore.health", "addressCity": "Boston", "addressCountry": "USA", "addressStreet1": "75 Francis St", "addressState": "MA", "addressPostcode": "02115", "employees": 150, "annualRecurringRevenue": 11000000, "idealCustomerProfile": True},
    {"name": "Quantum Bytes", "domainName": "quantumbytes.dev", "addressCity": "Portland", "addressCountry": "USA", "addressStreet1": "1120 NW Couch St", "addressState": "OR", "addressPostcode": "97209", "employees": 28, "annualRecurringRevenue": 950000, "idealCustomerProfile": False},
    {"name": "Saigon Digital", "domainName": "saigondigital.vn", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "123 Nguyen Hue Blvd", "addressState": "HCMC", "addressPostcode": "70000", "employees": 75, "annualRecurringRevenue": 2200000, "idealCustomerProfile": True},
]

# People will reference company IDs at runtime
PEOPLE_TEMPLATE = [
    {"nameFirstName": "Alice", "nameLastName": "Johnson", "emailsPrimaryEmail": "alice.johnson@acme.com", "phonePrimaryPhoneNumber": "+1-415-555-0101", "city": "San Francisco", "jobTitle": "VP Engineering", "linkedinUrl": "https://linkedin.com/in/alicejohnson", "avatarUrl": "https://i.pravatar.cc/150?u=alice", "companyIdx": 0},
    {"nameFirstName": "Bob", "nameLastName": "Chen", "emailsPrimaryEmail": "bob.chen@techvision.ai", "phonePrimaryPhoneNumber": "+1-212-555-0202", "city": "New York", "jobTitle": "CTO", "linkedinUrl": "https://linkedin.com/in/bobchen", "avatarUrl": "https://i.pravatar.cc/150?u=bob", "companyIdx": 1},
    {"nameFirstName": "Carol", "nameLastName": "Martinez", "emailsPrimaryEmail": "carol@cloudstack.io", "phonePrimaryPhoneNumber": "+1-512-555-0303", "city": "Austin", "jobTitle": "Head of Sales", "linkedinUrl": "https://linkedin.com/in/carolm", "avatarUrl": "https://i.pravatar.cc/150?u=carol", "companyIdx": 2},
    {"nameFirstName": "David", "nameLastName": "Kim", "emailsPrimaryEmail": "david.kim@dataflow.dev", "phonePrimaryPhoneNumber": "+1-206-555-0404", "city": "Seattle", "jobTitle": "Product Manager", "avatarUrl": "https://i.pravatar.cc/150?u=david", "companyIdx": 3},
    {"nameFirstName": "Emma", "nameLastName": "Wilson", "emailsPrimaryEmail": "emma.w@greenleaf.energy", "phonePrimaryPhoneNumber": "+1-720-555-0505", "city": "Denver", "jobTitle": "CEO", "linkedinUrl": "https://linkedin.com/in/emmawilson", "avatarUrl": "https://i.pravatar.cc/150?u=emma", "companyIdx": 4},
    {"nameFirstName": "Frank", "nameLastName": "O'Brien", "emailsPrimaryEmail": "frank@nexusfinancial.com", "phonePrimaryPhoneNumber": "+1-312-555-0606", "city": "Chicago", "jobTitle": "CFO", "avatarUrl": "https://i.pravatar.cc/150?u=frank", "companyIdx": 5},
    {"nameFirstName": "Grace", "nameLastName": "Lee", "emailsPrimaryEmail": "grace.lee@pixelforge.co", "phonePrimaryPhoneNumber": "+1-310-555-0707", "city": "Los Angeles", "jobTitle": "Creative Director", "linkedinUrl": "https://linkedin.com/in/gracelee", "avatarUrl": "https://i.pravatar.cc/150?u=grace", "companyIdx": 6},
    {"nameFirstName": "Henry", "nameLastName": "Patel", "emailsPrimaryEmail": "henry.patel@orbital.space", "phonePrimaryPhoneNumber": "+1-281-555-0808", "city": "Houston", "jobTitle": "VP Business Dev", "avatarUrl": "https://i.pravatar.cc/150?u=henry", "companyIdx": 7},
    {"nameFirstName": "Iris", "nameLastName": "Nguyen", "emailsPrimaryEmail": "iris@swiftlogistics.com", "phonePrimaryPhoneNumber": "+1-404-555-0909", "city": "Atlanta", "jobTitle": "Operations Manager", "linkedinUrl": "https://linkedin.com/in/irisnguyen", "avatarUrl": "https://i.pravatar.cc/150?u=iris", "companyIdx": 8},
    {"nameFirstName": "James", "nameLastName": "Taylor", "emailsPrimaryEmail": "james.t@medicore.health", "phonePrimaryPhoneNumber": "+1-617-555-1010", "city": "Boston", "jobTitle": "Director of IT", "avatarUrl": "https://i.pravatar.cc/150?u=james", "companyIdx": 9},
    {"nameFirstName": "Karen", "nameLastName": "Brown", "emailsPrimaryEmail": "karen@acme.com", "phonePrimaryPhoneNumber": "+1-415-555-1111", "city": "San Francisco", "jobTitle": "Account Executive", "avatarUrl": "https://i.pravatar.cc/150?u=karen", "companyIdx": 0},
    {"nameFirstName": "Leo", "nameLastName": "Garcia", "emailsPrimaryEmail": "leo.garcia@cloudstack.io", "phonePrimaryPhoneNumber": "+1-512-555-1212", "city": "Austin", "jobTitle": "Solutions Architect", "linkedinUrl": "https://linkedin.com/in/leogarcia", "avatarUrl": "https://i.pravatar.cc/150?u=leo", "companyIdx": 2},
    {"nameFirstName": "Minh", "nameLastName": "Tran", "emailsPrimaryEmail": "minh@saigondigital.vn", "phonePrimaryPhoneNumber": "+84-28-3823-1313", "city": "Ho Chi Minh City", "jobTitle": "Fullstack Developer", "linkedinUrl": "https://linkedin.com/in/minhtran", "avatarUrl": "https://i.pravatar.cc/150?u=minh", "companyIdx": 11},
    {"nameFirstName": "Nina", "nameLastName": "Rossi", "emailsPrimaryEmail": "nina@quantumbytes.dev", "phonePrimaryPhoneNumber": "+1-503-555-1414", "city": "Portland", "jobTitle": "Backend Engineer", "avatarUrl": "https://i.pravatar.cc/150?u=nina", "companyIdx": 10},
    {"nameFirstName": "Oscar", "nameLastName": "Dubois", "emailsPrimaryEmail": "oscar@nexusfinancial.com", "phonePrimaryPhoneNumber": "+1-312-555-1515", "city": "Chicago", "jobTitle": "Risk Analyst", "linkedinUrl": "https://linkedin.com/in/oscardubois", "avatarUrl": "https://i.pravatar.cc/150?u=oscar", "companyIdx": 5},
    {"nameFirstName": "Priya", "nameLastName": "Sharma", "emailsPrimaryEmail": "priya@orbital.space", "phonePrimaryPhoneNumber": "+1-281-555-1616", "city": "Houston", "jobTitle": "Systems Engineer", "avatarUrl": "https://i.pravatar.cc/150?u=priya", "companyIdx": 7},
    {"nameFirstName": "Quinn", "nameLastName": "Adams", "emailsPrimaryEmail": "quinn@greenleaf.energy", "phonePrimaryPhoneNumber": "+1-720-555-1717", "city": "Denver", "jobTitle": "Sustainability Lead", "avatarUrl": "https://i.pravatar.cc/150?u=quinn", "companyIdx": 4},
    {"nameFirstName": "Rachel", "nameLastName": "Wong", "emailsPrimaryEmail": "rachel.wong@techvision.ai", "phonePrimaryPhoneNumber": "+1-212-555-1818", "city": "New York", "jobTitle": "ML Engineer", "linkedinUrl": "https://linkedin.com/in/rachelwong", "avatarUrl": "https://i.pravatar.cc/150?u=rachel", "companyIdx": 1},
    {"nameFirstName": "Sam", "nameLastName": "Jackson", "emailsPrimaryEmail": "sam@medicore.health", "phonePrimaryPhoneNumber": "+1-617-555-1919", "city": "Boston", "jobTitle": "Clinical Data Analyst", "avatarUrl": "https://i.pravatar.cc/150?u=sam", "companyIdx": 9},
    {"nameFirstName": "Thao", "nameLastName": "Le", "emailsPrimaryEmail": "thao.le@saigondigital.vn", "phonePrimaryPhoneNumber": "+84-28-3823-2020", "city": "Ho Chi Minh City", "jobTitle": "UI/UX Designer", "linkedinUrl": "https://linkedin.com/in/thaole", "avatarUrl": "https://i.pravatar.cc/150?u=thao", "companyIdx": 11},
]

OPPORTUNITIES_TEMPLATE = [
    {"name": "Acme Enterprise License", "stage": "WON", "amount": 480000, "closeDate": "2026-02-15T00:00:00Z", "probability": 100, "companyIdx": 0, "contactIdx": 0},
    {"name": "TechVision AI Platform", "stage": "NEGOTIATION", "amount": 250000, "closeDate": "2026-04-30T00:00:00Z", "probability": 75, "companyIdx": 1, "contactIdx": 1},
    {"name": "CloudStack Migration", "stage": "PROPOSAL", "amount": 185000, "closeDate": "2026-05-15T00:00:00Z", "probability": 50, "companyIdx": 2, "contactIdx": 2},
    {"name": "DataFlow Analytics Suite", "stage": "MEETING", "amount": 92000, "closeDate": "2026-06-01T00:00:00Z", "probability": 30, "companyIdx": 3, "contactIdx": 3},
    {"name": "GreenLeaf IoT Monitoring", "stage": "INCOMING", "amount": 340000, "closeDate": "2026-07-01T00:00:00Z", "probability": 15, "companyIdx": 4, "contactIdx": 4},
    {"name": "Nexus Compliance Module", "stage": "WON", "amount": 620000, "closeDate": "2026-01-20T00:00:00Z", "probability": 100, "companyIdx": 5, "contactIdx": 5},
    {"name": "PixelForge Design System", "stage": "LOST", "amount": 45000, "closeDate": "2026-03-01T00:00:00Z", "probability": 0, "companyIdx": 6, "contactIdx": 6},
    {"name": "Orbital Launch Tracker", "stage": "NEGOTIATION", "amount": 1200000, "closeDate": "2026-05-30T00:00:00Z", "probability": 65, "companyIdx": 7, "contactIdx": 7},
    {"name": "SwiftLogistics Route Optimizer", "stage": "PROPOSAL", "amount": 175000, "closeDate": "2026-06-15T00:00:00Z", "probability": 45, "companyIdx": 8, "contactIdx": 8},
    {"name": "MediCore Patient Portal", "stage": "MEETING", "amount": 295000, "closeDate": "2026-07-15T00:00:00Z", "probability": 25, "companyIdx": 9, "contactIdx": 9},
    {"name": "Quantum Bytes Dev Tools", "stage": "INCOMING", "amount": 38000, "closeDate": "2026-08-01T00:00:00Z", "probability": 10, "companyIdx": 10, "contactIdx": 13},
    {"name": "Saigon Digital Web Platform", "stage": "PROPOSAL", "amount": 120000, "closeDate": "2026-05-01T00:00:00Z", "probability": 55, "companyIdx": 11, "contactIdx": 12},
    {"name": "Acme Data Warehouse", "stage": "NEGOTIATION", "amount": 310000, "closeDate": "2026-04-15T00:00:00Z", "probability": 70, "companyIdx": 0, "contactIdx": 10},
    {"name": "GreenLeaf Solar Dashboard", "stage": "WON", "amount": 155000, "closeDate": "2026-03-10T00:00:00Z", "probability": 100, "companyIdx": 4, "contactIdx": 16},
    {"name": "Nexus Trading Platform", "stage": "MEETING", "amount": 850000, "closeDate": "2026-08-30T00:00:00Z", "probability": 20, "companyIdx": 5, "contactIdx": 14},
    {"name": "Orbital Ground Control", "stage": "LOST", "amount": 750000, "closeDate": "2026-02-28T00:00:00Z", "probability": 0, "companyIdx": 7, "contactIdx": 15},
]

TASKS = [
    {"title": "Follow up with Alice on contract renewal", "body": "Acme's enterprise license expires in Q3. Schedule a call to discuss renewal terms and potential upsell to Premium tier.", "status": "TODO", "dueAt": "2026-04-05T09:00:00Z"},
    {"title": "Prepare TechVision demo environment", "body": "Set up a sandbox with sample AI models and test data for Bob's team evaluation next week.", "status": "IN_PROGRESS", "dueAt": "2026-04-02T14:00:00Z"},
    {"title": "Send CloudStack proposal v2", "body": "Carol requested updated pricing with volume discounts. Include migration timeline and SLA terms.", "status": "TODO", "dueAt": "2026-04-07T10:00:00Z"},
    {"title": "Review Nexus compliance requirements", "body": "Frank shared their SOC2 and GDPR checklist. Map our features against each requirement before Thursday meeting.", "status": "IN_PROGRESS", "dueAt": "2026-04-03T16:00:00Z"},
    {"title": "Update opportunity pipeline report", "body": "Monthly pipeline review is next Monday. Pull latest numbers and prepare the deck with win/loss analysis.", "status": "TODO", "dueAt": "2026-04-06T11:00:00Z"},
    {"title": "Schedule Orbital technical deep-dive", "body": "Henry wants a 2-hour session on our API architecture. Coordinate with engineering team for availability.", "status": "TODO", "dueAt": "2026-04-08T09:00:00Z"},
    {"title": "Close out PixelForge opportunity", "body": "Grace confirmed they went with a competitor. Document lessons learned and update CRM status.", "status": "DONE", "dueAt": "2026-03-15T17:00:00Z"},
    {"title": "Onboard MediCore Health team", "body": "James signed the contract. Set up their workspace, send welcome emails, and schedule kickoff.", "status": "IN_PROGRESS", "dueAt": "2026-04-01T10:00:00Z"},
    {"title": "Draft Q1 revenue summary", "body": "Compile all closed deals from Q1 including Acme, Nexus, and GreenLeaf Solar. Calculate MRR impact.", "status": "DONE", "dueAt": "2026-03-31T18:00:00Z"},
    {"title": "Research Saigon Digital competitors", "body": "Minh mentioned they're evaluating 3 other platforms. Research competitor pricing and feature gaps.", "status": "TODO", "dueAt": "2026-04-04T13:00:00Z"},
    {"title": "Fix integration bug for SwiftLogistics", "body": "Iris reported that webhook notifications are delayed by 30+ minutes. Escalate to engineering.", "status": "IN_PROGRESS", "dueAt": "2026-04-02T09:00:00Z"},
    {"title": "Prepare quarterly board presentation", "body": "Include pipeline overview, win rate trends, customer acquisition cost, and expansion revenue metrics.", "status": "TODO", "dueAt": "2026-04-10T09:00:00Z"},
    {"title": "Send handoff notes for Quantum Bytes", "body": "Nina's team is small — they need a lightweight onboarding. Write a 1-page quickstart guide.", "status": "TODO", "dueAt": "2026-04-09T14:00:00Z"},
    {"title": "Renew Slack and Zoom licenses", "body": "Annual renewal due April 15. Get approval from finance and process the invoices.", "status": "TODO", "dueAt": "2026-04-12T10:00:00Z"},
    {"title": "Plan customer appreciation event", "body": "Q2 customer meetup in San Francisco. Book venue, send invites to top 20 accounts, plan agenda.", "status": "TODO", "dueAt": "2026-04-20T09:00:00Z"},
]

NOTES = [
    {"title": "Acme Corp — Key Decision Makers", "body": "Alice Johnson (VP Eng) is the technical champion. Karen Brown (AE) handles procurement. Budget approved by their CFO in January. They prefer annual billing with net-30 terms."},
    {"title": "TechVision AI — Competitive Intel", "body": "Bob mentioned they're also evaluating Salesforce and HubSpot. Our edge: native AI workflow builder and lower per-seat cost. Key concern: data residency — they need US-only hosting."},
    {"title": "Q1 Win/Loss Analysis", "body": "Wins: Acme (existing relationship + technical fit), Nexus (compliance features), GreenLeaf Solar (fast deployment). Losses: PixelForge (budget constraints — they chose a freemium tool). Pipeline trend: average deal size up 15% QoQ."},
    {"title": "Product Feedback — Top Requests", "body": "1. Custom workflow templates (asked by 4 accounts)\n2. Bulk import from CSV (Iris, SwiftLogistics)\n3. Mobile app (Henry, Orbital)\n4. Slack integration for notifications (multiple)\n5. Advanced reporting with custom date ranges"},
    {"title": "Pricing Strategy Notes", "body": "Current tiers: Starter ($29/seat), Pro ($79/seat), Enterprise (custom). Considering a new Growth tier at $49/seat to capture mid-market. Need to model impact on existing Pro customers who might downgrade."},
    {"title": "Orbital Dynamics — Technical Requirements", "body": "Henry's team needs: 99.99% uptime SLA, SOC2 Type II, real-time data sync with their existing Jira instance, custom API rate limits (10K req/min), and dedicated infrastructure option."},
    {"title": "Meeting Notes — GreenLeaf Kickoff", "body": "Attendees: Emma Wilson (CEO), Quinn Adams (Sustainability Lead), our team.\nDecided: Phase 1 deploys IoT dashboard by April 15. Phase 2 adds predictive analytics in Q3.\nAction items: Send API docs to Quinn, schedule weekly syncs on Thursdays."},
    {"title": "Saigon Digital Partnership Opportunity", "body": "Minh and Thao proposed a reseller partnership for Southeast Asia. They have 50+ clients in Vietnam and Thailand. Could be a significant channel. Need to discuss with leadership and draft a partner agreement."},
]

# ── Main ────────────────────────────────────────────────────────

def main():
    print("🔑 Logging in...")
    token = login()
    print(f"   Token: {token[:20]}...")

    # Create companies
    print(f"\n🏢 Creating {len(COMPANIES)} companies...")
    company_ids = []
    for c in COMPANIES:
        cid = create(token, "company", c)
        if cid:
            company_ids.append(cid)
            print(f"   ✓ {c['name']} → {cid[:8]}")
        else:
            company_ids.append(None)
            print(f"   ✗ {c['name']} FAILED")

    # Create people with company references
    print(f"\n👤 Creating {len(PEOPLE_TEMPLATE)} people...")
    person_ids = []
    for p in PEOPLE_TEMPLATE:
        data = {k: v for k, v in p.items() if k != "companyIdx"}
        idx = p["companyIdx"]
        if idx < len(company_ids) and company_ids[idx]:
            data["companyId"] = company_ids[idx]
        pid = create(token, "person", data)
        if pid:
            person_ids.append(pid)
            print(f"   ✓ {p['nameFirstName']} {p['nameLastName']} → {pid[:8]}")
        else:
            person_ids.append(None)
            print(f"   ✗ {p['nameFirstName']} {p['nameLastName']} FAILED")

    # Create opportunities with company and contact references
    print(f"\n💰 Creating {len(OPPORTUNITIES_TEMPLATE)} opportunities...")
    for o in OPPORTUNITIES_TEMPLATE:
        data = {k: v for k, v in o.items() if k not in ("companyIdx", "contactIdx")}
        cidx = o["companyIdx"]
        pidx = o["contactIdx"]
        if cidx < len(company_ids) and company_ids[cidx]:
            data["companyId"] = company_ids[cidx]
        if pidx < len(person_ids) and person_ids[pidx]:
            data["pointOfContactId"] = person_ids[pidx]
        oid = create(token, "opportunity", data)
        if oid:
            print(f"   ✓ {o['name']} ({o['stage']}, ${o['amount']:,}) → {oid[:8]}")
        else:
            print(f"   ✗ {o['name']} FAILED")

    # Create tasks
    print(f"\n✅ Creating {len(TASKS)} tasks...")
    for t in TASKS:
        tid = create(token, "task", t)
        if tid:
            print(f"   ✓ [{t['status']}] {t['title'][:50]}... → {tid[:8]}")
        else:
            print(f"   ✗ {t['title'][:50]} FAILED")

    # Create notes
    print(f"\n📝 Creating {len(NOTES)} notes...")
    for n in NOTES:
        nid = create(token, "note", n)
        if nid:
            print(f"   ✓ {n['title'][:50]}... → {nid[:8]}")
        else:
            print(f"   ✗ {n['title'][:50]} FAILED")

    # ── Module Seed Tracking ──
    module_counts = {}

    # ── Get Member ID for audit fields ──
    member_id = get_member_id(token)
    if member_id:
        print(f"\n👤 Member ID: {member_id[:8]}...")
    else:
        print("\n⚠️  No member found — audit fields will be empty")

    # ══════════════════════════════════════════════════════════════
    # HRM Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "hrm"):
        print("\n🏢 Seeding HRM module...")
        hrm_count = 0

        # Departments
        dept_data = [
            {"name": "Engineering", "description": "Software development and infrastructure"},
            {"name": "Sales", "description": "Revenue generation and client relationships"},
            {"name": "Operations", "description": "Day-to-day business operations"},
        ]
        dept_ids = []
        for d in dept_data:
            did = create(token, "department", d)
            dept_ids.append(did)
            if did:
                hrm_count += 1
                print(f"   ✓ Dept: {d['name']}")

        # Employees
        emp_data = [
            {"nameFirstName": "John", "nameLastName": "Smith", "emailsPrimaryEmail": "john@company.com", "jobTitle": "Senior Developer", "departmentId": dept_ids[0] if dept_ids[0] else None, "salary": 95000, "status": "ACTIVE", "companyId": company_ids[0] if company_ids else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Sarah", "nameLastName": "Davis", "emailsPrimaryEmail": "sarah@company.com", "jobTitle": "Sales Manager", "departmentId": dept_ids[1] if len(dept_ids) > 1 and dept_ids[1] else None, "salary": 88000, "status": "ACTIVE", "companyId": company_ids[1] if len(company_ids) > 1 else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Mike", "nameLastName": "Wilson", "emailsPrimaryEmail": "mike@company.com", "jobTitle": "DevOps Engineer", "departmentId": dept_ids[0] if dept_ids[0] else None, "salary": 92000, "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Lisa", "nameLastName": "Chen", "emailsPrimaryEmail": "lisa@company.com", "jobTitle": "Product Designer", "departmentId": dept_ids[0] if dept_ids[0] else None, "salary": 85000, "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Tom", "nameLastName": "Brown", "emailsPrimaryEmail": "tom@company.com", "jobTitle": "QA Lead", "departmentId": dept_ids[0] if dept_ids[0] else None, "salary": 82000, "status": "ON_LEAVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Amy", "nameLastName": "Park", "emailsPrimaryEmail": "amy@company.com", "jobTitle": "Account Executive", "departmentId": dept_ids[1] if len(dept_ids) > 1 and dept_ids[1] else None, "salary": 78000, "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Dan", "nameLastName": "Lee", "emailsPrimaryEmail": "dan@company.com", "jobTitle": "Ops Manager", "departmentId": dept_ids[2] if len(dept_ids) > 2 and dept_ids[2] else None, "salary": 90000, "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Eva", "nameLastName": "Martinez", "emailsPrimaryEmail": "eva@company.com", "jobTitle": "Intern", "departmentId": dept_ids[0] if dept_ids[0] else None, "salary": 45000, "status": "TERMINATED", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        emp_ids = []
        for e in emp_data:
            clean = {k: v for k, v in e.items() if v is not None}
            eid = create(token, "employee", clean)
            emp_ids.append(eid)
            if eid:
                hrm_count += 1
                print(f"   ✓ Employee: {e['nameFirstName']} {e['nameLastName']}")

        # Leave Requests
        lr_data = [
            {"employeeId": emp_ids[0], "leaveType": "ANNUAL", "startDate": "2026-04-10T00:00:00Z", "endDate": "2026-04-14T00:00:00Z", "status": "PENDING", "reason": "Family vacation", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[1], "leaveType": "SICK", "startDate": "2026-03-20T00:00:00Z", "endDate": "2026-03-21T00:00:00Z", "status": "APPROVED", "reason": "Flu", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[2], "leaveType": "PERSONAL", "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-05-02T00:00:00Z", "status": "REJECTED", "reason": "Moving day", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "leaveType": "ANNUAL", "startDate": "2026-03-25T00:00:00Z", "endDate": "2026-04-05T00:00:00Z", "status": "CANCELLED", "reason": "Extended leave", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for lr in lr_data:
            clean = {k: v for k, v in lr.items() if v is not None}
            lid = create(token, "leaveRequest", clean)
            if lid:
                hrm_count += 1
                print(f"   ✓ LeaveRequest: {lr['leaveType']} ({lr['status']})")

        # Attendance
        att_data = [
            {"employeeId": emp_ids[0], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:30:00Z", "checkOut": "2026-03-31T17:30:00Z", "hoursWorked": 9, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[1], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T09:15:00Z", "checkOut": "2026-03-31T18:00:00Z", "hoursWorked": 8.75, "status": "LATE", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[2], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:00:00Z", "checkOut": "2026-03-31T17:00:00Z", "hoursWorked": 9, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[3], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:00:00Z", "checkOut": "2026-03-31T12:00:00Z", "hoursWorked": 4, "status": "HALF_DAY", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "date": "2026-03-31T00:00:00Z", "status": "ABSENT", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for a in att_data:
            clean = {k: v for k, v in a.items() if v is not None}
            aid = create(token, "attendance", clean)
            if aid:
                hrm_count += 1
                print(f"   ✓ Attendance: {a['status']}")

        # Payroll
        pay_data = [
            {"employeeId": emp_ids[0], "period": "2026-03", "baseSalary": 7916, "deductions": 1583, "bonuses": 500, "netPay": 6833, "status": "PAID", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[1], "period": "2026-03", "baseSalary": 7333, "deductions": 1466, "bonuses": 0, "netPay": 5867, "status": "PROCESSED", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[2], "period": "2026-03", "baseSalary": 7666, "deductions": 1533, "bonuses": 200, "netPay": 6333, "status": "DRAFT", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for p in pay_data:
            clean = {k: v for k, v in p.items() if v is not None}
            pid = create(token, "payroll", clean)
            if pid:
                hrm_count += 1
                print(f"   ✓ Payroll: {p['period']} ({p['status']})")

        module_counts["HRM"] = hrm_count
        print(f"   HRM seeding complete! ({hrm_count} records)")
    else:
        print("\n⏭️  HRM module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Project (PMBOK 8) Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "project"):
        print("\n📋 Seeding Project module...")
        proj_count = 0

        # Projects
        proj_data = [
            {"name": "Website Redesign", "description": "Complete overhaul of corporate website with modern UX", "status": "EXECUTING", "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "actualCost": 95000, "plannedValue": 250000, "earnedValue": 105000, "companyId": company_ids[0] if company_ids else None, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "ERP Integration", "description": "Integrate BPMS with client ERP system for data sync", "status": "PLANNING", "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-09-30T00:00:00Z", "actualCost": 0, "plannedValue": 480000, "earnedValue": 0, "companyId": company_ids[5] if len(company_ids) > 5 else None, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Mobile App Launch", "description": "Cross-platform mobile app for field service teams", "status": "MONITORING_CONTROLLING", "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-08-15T00:00:00Z", "actualCost": 42000, "plannedValue": 350000, "earnedValue": 35000, "companyId": company_ids[7] if len(company_ids) > 7 else None, "createdBy": member_id, "modifiedBy": member_id},
        ]
        proj_ids = []
        for pr in proj_data:
            clean = {k: v for k, v in pr.items() if v is not None}
            pid = create(token, "project", clean)
            proj_ids.append(pid)
            if pid:
                proj_count += 1
                print(f"   ✓ Project: {pr['name']}")

        # Phases
        phase_data = [
            {"name": "Discovery", "projectId": proj_ids[0], "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-02-15T00:00:00Z", "status": "CLOSING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Design", "projectId": proj_ids[0], "startDate": "2026-02-16T00:00:00Z", "endDate": "2026-03-31T00:00:00Z", "status": "CLOSING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Development", "projectId": proj_ids[0], "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-05-31T00:00:00Z", "status": "EXECUTION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Testing & QA", "projectId": proj_ids[0], "startDate": "2026-06-01T00:00:00Z", "endDate": "2026-06-20T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Requirements", "projectId": proj_ids[1], "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
        ]
        phase_ids = []
        for ph in phase_data:
            clean = {k: v for k, v in ph.items() if v is not None}
            phid = create(token, "phase", clean)
            phase_ids.append(phid)
            if phid:
                proj_count += 1
                print(f"   ✓ Phase: {ph['name']}")

        # Milestones
        ms_data = [
            {"name": "Discovery Sign-off", "projectId": proj_ids[0], "dueDate": "2026-02-15T00:00:00Z", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Design Approval", "projectId": proj_ids[0], "dueDate": "2026-03-31T00:00:00Z", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Beta Release", "projectId": proj_ids[0], "dueDate": "2026-05-15T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Go Live", "projectId": proj_ids[0], "dueDate": "2026-06-30T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "ERP Kickoff", "projectId": proj_ids[1], "dueDate": "2026-04-01T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "App Store Submission", "projectId": proj_ids[2], "dueDate": "2026-07-15T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ms in ms_data:
            clean = {k: v for k, v in ms.items() if v is not None}
            mid = create(token, "milestone", clean)
            if mid:
                proj_count += 1
                print(f"   ✓ Milestone: {ms['name']}")

        # Work Packages (with WBS hierarchy and dependencies)
        wp_data = [
            {"title": "User Research", "projectId": proj_ids[0], "phaseId": phase_ids[0] if phase_ids[0] else None, "status": "CLOSED", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Stakeholder Interviews", "projectId": proj_ids[0], "phaseId": phase_ids[0] if phase_ids[0] else None, "status": "CLOSED", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Wireframes", "projectId": proj_ids[0], "phaseId": phase_ids[1] if len(phase_ids) > 1 and phase_ids[1] else None, "status": "CLOSED", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Visual Design", "projectId": proj_ids[0], "phaseId": phase_ids[1] if len(phase_ids) > 1 and phase_ids[1] else None, "status": "CLOSED", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Frontend Development", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "IN_PROGRESS", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API Integration", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "IN_PROGRESS", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Database Migration", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Unit Tests", "projectId": proj_ids[0], "phaseId": phase_ids[3] if len(phase_ids) > 3 and phase_ids[3] else None, "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Performance Testing", "projectId": proj_ids[0], "phaseId": phase_ids[3] if len(phase_ids) > 3 and phase_ids[3] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Requirements Gathering", "projectId": proj_ids[1], "phaseId": phase_ids[4] if len(phase_ids) > 4 and phase_ids[4] else None, "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Vendor Assessment", "projectId": proj_ids[1], "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "UI Prototyping", "projectId": proj_ids[2], "status": "IN_PROGRESS", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "iOS Development", "projectId": proj_ids[2], "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Android Development", "projectId": proj_ids[2], "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Backend APIs for Mobile", "projectId": proj_ids[2], "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        wp_ids = []
        for wp in wp_data:
            clean = {k: v for k, v in wp.items() if v is not None}
            wid = create(token, "workPackage", clean)
            wp_ids.append(wid)
            if wid:
                proj_count += 1
                print(f"   ✓ WP: {wp['title']}")

        # Set parent references for child WPs
        parent_child = [(0, 1), (2, 3), (4, 5), (4, 6), (7, 8), (9, 10)]
        for parent_idx, child_idx in parent_child:
            if wp_ids[parent_idx] and wp_ids[child_idx]:
                gql(f'mutation($data: WorkPackageUpdateInput!) {{ updateWorkPackage(id: "{wp_ids[child_idx]}", data: $data) {{ id }} }}',
                    {"data": {"parentWorkPackageId": wp_ids[parent_idx]}}, token)

        # Set dependencies
        dep_pairs = [(2, 0), (4, 2), (7, 4)]  # Wireframes depends on Research, Frontend on Wireframes, Tests on Frontend
        for wp_idx, dep_idx in dep_pairs:
            if wp_ids[wp_idx] and wp_ids[dep_idx]:
                gql(f'mutation($data: WorkPackageUpdateInput!) {{ updateWorkPackage(id: "{wp_ids[wp_idx]}", data: $data) {{ id }} }}',
                    {"data": {"dependsOnId": wp_ids[dep_idx]}}, token)

        # Time Entries
        te_data = [
            {"workPackageId": wp_ids[0], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-01-20T00:00:00Z", "hours": 8, "description": "User interview sessions", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[0], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-01-21T00:00:00Z", "hours": 6, "description": "Research synthesis", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[2], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-02-20T00:00:00Z", "hours": 8, "description": "Low-fidelity wireframes", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[3], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-03-05T00:00:00Z", "hours": 10, "description": "Visual design system", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[4], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-05T00:00:00Z", "hours": 8, "description": "React component library", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[4], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-06T00:00:00Z", "hours": 7, "description": "Page templates", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[5], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-10T00:00:00Z", "hours": 8, "description": "REST API integration", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[5], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-11T00:00:00Z", "hours": 6, "description": "Error handling", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[11], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-15T00:00:00Z", "hours": 8, "description": "Mobile UI prototypes", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[11], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-16T00:00:00Z", "hours": 5, "description": "User flow refinement", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for te in te_data:
            clean = {k: v for k, v in te.items() if v is not None}
            teid = create(token, "timeEntry", clean)
            if teid:
                proj_count += 1
                print(f"   ✓ TimeEntry: {te['description']}")

        # Risks
        risk_data = [
            {"title": "Scope Creep", "projectId": proj_ids[0], "probability": "HIGH", "impact": "HIGH", "status": "IDENTIFIED", "riskResponse": "MITIGATE", "description": "Stakeholders keep adding features mid-sprint", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Key Developer Turnover", "projectId": proj_ids[0], "probability": "MEDIUM", "impact": "HIGH", "status": "RESPONDING", "riskResponse": "MITIGATE", "description": "Lead frontend developer considering other offers", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API Compatibility Issues", "projectId": proj_ids[1], "probability": "HIGH", "impact": "MEDIUM", "status": "ANALYZING", "riskResponse": "AVOID", "description": "Legacy ERP uses SOAP — may need adapter layer", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Budget Overrun", "projectId": proj_ids[2], "probability": "MEDIUM", "impact": "HIGH", "status": "IDENTIFIED", "riskResponse": "TRANSFER", "description": "Cross-platform development more complex than estimated", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "App Store Rejection", "projectId": proj_ids[2], "probability": "LOW", "impact": "MEDIUM", "status": "MONITORING", "riskResponse": "ACCEPT", "description": "Apple review guidelines keep changing", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for r in risk_data:
            clean = {k: v for k, v in r.items() if v is not None}
            rid = create(token, "risk", clean)
            if rid:
                proj_count += 1
                print(f"   ✓ Risk: {r['title']}")

        # Stakeholders
        sh_data = [
            {"projectId": proj_ids[0], "name": "Alice Johnson", "contactPersonId": person_ids[0] if person_ids else None, "role": "Sponsor", "influence": "HIGH", "engagement": "LEADING", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "name": "Carol Martinez", "contactPersonId": person_ids[2] if len(person_ids) > 2 else None, "role": "Key User", "influence": "MEDIUM", "engagement": "SUPPORTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "name": "Frank O'Brien", "contactPersonId": person_ids[5] if len(person_ids) > 5 else None, "role": "Sponsor", "influence": "HIGH", "engagement": "LEADING", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "name": "Henry Patel", "contactPersonId": person_ids[7] if len(person_ids) > 7 else None, "role": "Key User", "influence": "MEDIUM", "engagement": "SUPPORTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for sh in sh_data:
            clean = {k: v for k, v in sh.items() if v is not None}
            sid = create(token, "stakeholder", clean)
            if sid:
                proj_count += 1
                print(f"   ✓ Stakeholder: {sh['role']}")

        # Change Requests
        cr_data = [
            {"projectId": proj_ids[0], "title": "Add multilingual support", "description": "Stakeholder requests EN/VI language toggle on all pages", "status": "APPROVED", "priority": "MEDIUM", "impact": "MEDIUM", "category": "SCOPE", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "title": "Integrate analytics dashboard", "description": "Marketing wants Google Analytics 4 event tracking", "status": "SUBMITTED", "priority": "LOW", "impact": "LOW", "category": "SCOPE", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "title": "Add real-time sync requirement", "description": "CFO wants live data feed instead of batch sync", "status": "UNDER_REVIEW", "priority": "HIGH", "impact": "HIGH", "category": "COST", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for cr in cr_data:
            clean = {k: v for k, v in cr.items() if v is not None}
            crid = create(token, "changeRequest", clean)
            if crid:
                proj_count += 1
                print(f"   ✓ ChangeRequest: {cr['title']}")

        # Resource Allocations
        ra_data = [
            {"projectId": proj_ids[0], "memberId": member_id, "role": "Senior Frontend Dev", "allocationPercent": 100, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "memberId": member_id, "role": "UX Designer", "allocationPercent": 50, "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "memberId": member_id, "role": "QA Engineer", "allocationPercent": 100, "startDate": "2026-06-01T00:00:00Z", "endDate": "2026-06-20T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "memberId": member_id, "role": "Integration Architect", "allocationPercent": 75, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-09-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "memberId": member_id, "role": "iOS Developer", "allocationPercent": 100, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-07-31T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "memberId": member_id, "role": "Android Developer", "allocationPercent": 100, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-07-31T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ra in ra_data:
            clean = {k: v for k, v in ra.items() if v is not None}
            raid = create(token, "resourceAllocation", clean)
            if raid:
                proj_count += 1
                print(f"   ✓ Resource: {ra['role']}")

        module_counts["Project"] = proj_count
        print(f"   Project seeding complete! ({proj_count} records)")
    else:
        print("\n⏭️  Project module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Finance Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "finance"):
        print("\n💵 Seeding Finance module...")
        fin_count = 0

        # Accounts
        acct_data = [
            {"name": "Operating Account", "accountType": "ASSET", "balance": 524000, "currency": "USD", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Accounts Receivable", "accountType": "ASSET", "balance": 185000, "currency": "USD", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Accounts Payable", "accountType": "LIABILITY", "balance": 67000, "currency": "USD", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Revenue", "accountType": "REVENUE", "balance": 1255000, "currency": "USD", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        acct_ids = []
        for a in acct_data:
            clean = {k: v for k, v in a.items() if v is not None}
            aid = create(token, "account", clean)
            acct_ids.append(aid)
            if aid:
                fin_count += 1
                print(f"   ✓ Account: {a['name']}")

        # Invoices
        inv_data = [
            {"invoiceNumber": "INV-2026-001", "companyId": company_ids[0] if company_ids else None, "amount": 480000, "tax": 0, "total": 480000, "status": "PAID", "issuedDate": "2026-02-15T00:00:00Z", "dueDate": "2026-03-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-002", "companyId": company_ids[5] if len(company_ids) > 5 else None, "amount": 620000, "tax": 0, "total": 620000, "status": "PAID", "issuedDate": "2026-01-20T00:00:00Z", "dueDate": "2026-02-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-003", "companyId": company_ids[4] if len(company_ids) > 4 else None, "amount": 155000, "tax": 0, "total": 155000, "status": "PAID", "issuedDate": "2026-03-10T00:00:00Z", "dueDate": "2026-04-10T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-004", "companyId": company_ids[1] if len(company_ids) > 1 else None, "amount": 125000, "tax": 0, "total": 125000, "status": "SENT", "issuedDate": "2026-03-25T00:00:00Z", "dueDate": "2026-04-25T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-005", "companyId": company_ids[2] if len(company_ids) > 2 else None, "amount": 92500, "tax": 0, "total": 92500, "status": "DRAFT", "issuedDate": "2026-03-30T00:00:00Z", "dueDate": "2026-04-30T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-006", "companyId": company_ids[8] if len(company_ids) > 8 else None, "amount": 87500, "tax": 0, "total": 87500, "status": "OVERDUE", "issuedDate": "2026-02-01T00:00:00Z", "dueDate": "2026-03-01T00:00:00Z", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        inv_ids = []
        for inv in inv_data:
            clean = {k: v for k, v in inv.items() if v is not None}
            iid = create(token, "invoice", clean)
            inv_ids.append(iid)
            if iid:
                fin_count += 1
                print(f"   ✓ Invoice: {inv['invoiceNumber']} ({inv['status']})")

        # Payments
        pmt_data = [
            {"invoiceId": inv_ids[0], "amount": 480000, "date": "2026-03-10T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "WT-20260310-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[1], "amount": 310000, "date": "2026-02-10T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "WT-20260210-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[1], "amount": 310000, "date": "2026-02-18T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "WT-20260218-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[2], "amount": 155000, "date": "2026-03-28T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "ACH-20260328-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[3], "amount": 62500, "date": "2026-03-28T00:00:00Z", "method": "CHECK", "referenceNumber": "CHK-4521", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[3], "amount": 62500, "method": "CHECK", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[5], "amount": 43750, "date": "2026-03-15T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "WT-20260315-002", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[5], "amount": 43750, "method": "BANK_TRANSFER", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for pm in pmt_data:
            clean = {k: v for k, v in pm.items() if v is not None}
            pmid = create(token, "payment", clean)
            if pmid:
                fin_count += 1
                print(f"   ✓ Payment: {pm['amount']:,} ({pm['method']})")

        # Expenses
        exp_data = [
            {"title": "AWS hosting Q1", "amount": 12500, "category": "EQUIPMENT", "date": "2026-03-31T00:00:00Z", "status": "APPROVED", "description": "Amazon Web Services", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Office supplies", "amount": 850, "category": "OFFICE", "date": "2026-03-15T00:00:00Z", "status": "APPROVED", "description": "Staples order", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Team lunch — Q1 celebration", "amount": 420, "category": "OTHER", "date": "2026-03-28T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Figma annual license", "amount": 1800, "category": "SOFTWARE", "date": "2026-01-15T00:00:00Z", "status": "APPROVED", "description": "Figma Inc", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Conference travel — SaaStr", "amount": 3200, "category": "TRAVEL", "date": "2026-03-10T00:00:00Z", "status": "APPROVED", "description": "Delta Airlines", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Client dinner — Nexus Financial", "amount": 680, "category": "OTHER", "date": "2026-02-20T00:00:00Z", "status": "APPROVED", "description": "Gibson's Steakhouse", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Security audit", "amount": 15000, "category": "OTHER", "date": "2026-02-01T00:00:00Z", "status": "APPROVED", "description": "CrowdStrike", "projectId": proj_ids[0] if 'proj_ids' in dir() and proj_ids and proj_ids[0] else None, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Contractor — mobile UI design", "amount": 8500, "category": "OTHER", "date": "2026-03-20T00:00:00Z", "status": "PENDING", "description": "Freelance Design Co", "projectId": proj_ids[2] if 'proj_ids' in dir() and len(proj_ids) > 2 and proj_ids[2] else None, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Slack Business+ annual", "amount": 2400, "category": "SOFTWARE", "date": "2026-01-01T00:00:00Z", "status": "APPROVED", "description": "Slack Technologies", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Legal review — partner agreement", "amount": 4500, "category": "OTHER", "date": "2026-03-25T00:00:00Z", "status": "PENDING", "description": "Baker McKenzie", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ex in exp_data:
            clean = {k: v for k, v in ex.items() if v is not None}
            eid = create(token, "expense", clean)
            if eid:
                fin_count += 1
                print(f"   ✓ Expense: {ex['title']}")

        # Budgets
        budget_data = [
            {"name": "Q2 2026 Operating Budget", "totalAmount": 450000, "spentAmount": 0, "remainingAmount": 450000, "fiscalYear": "2026-Q2", "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Engineering Infrastructure 2026", "totalAmount": 180000, "spentAmount": 52000, "remainingAmount": 128000, "fiscalYear": "2026", "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for b in budget_data:
            clean = {k: v for k, v in b.items() if v is not None}
            bid = create(token, "budget", clean)
            if bid:
                fin_count += 1
                print(f"   ✓ Budget: {b['name']}")

        module_counts["Finance"] = fin_count
        print(f"   Finance seeding complete! ({fin_count} records)")
    else:
        print("\n⏭️  Finance module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Inventory Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "inventory"):
        print("\n📦 Seeding Inventory module...")
        inv_count = 0

        # Suppliers
        sup_data = [
            {"name": "Global Tech Parts", "contactEmail": "orders@globaltechparts.com", "contactPhone": "+1-800-555-0100", "address": "500 Industrial Blvd, Chicago, IL", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Pacific Components Ltd", "contactEmail": "sales@pacificcomp.com", "contactPhone": "+852-2555-0200", "address": "88 Harbour Rd, Wan Chai, Hong Kong", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "EuroParts GmbH", "contactEmail": "info@europarts.de", "contactPhone": "+49-89-555-0300", "address": "Industriestr 42, Munich, Germany", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "QuickShip Supplies", "contactEmail": "orders@quickship.com", "contactPhone": "+1-888-555-0400", "address": "200 Logistics Way, Atlanta, GA", "status": "INACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Saigon Electronics", "contactEmail": "export@saigonelec.vn", "contactPhone": "+84-28-3555-0500", "address": "45 Le Loi, District 1, HCMC, Vietnam", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        sup_ids = []
        for s in sup_data:
            clean = {k: v for k, v in s.items() if v is not None}
            sid = create(token, "supplier", clean)
            sup_ids.append(sid)
            if sid:
                inv_count += 1
                print(f"   ✓ Supplier: {s['name']}")

        # Warehouses
        wh_data = [
            {"name": "Main Warehouse", "address": "500 Industrial Blvd, Chicago, IL", "capacity": 10000, "status": "ACTIVE"},
            {"name": "West Coast Depot", "address": "1200 Harbor Dr, Long Beach, CA", "capacity": 5000, "status": "ACTIVE"},
        ]
        wh_ids = []
        for w in wh_data:
            clean = {k: v for k, v in w.items() if v is not None}
            wid = create(token, "warehouse", clean)
            wh_ids.append(wid)
            if wid:
                inv_count += 1
                print(f"   ✓ Warehouse: {w['name']}")

        # Products
        prod_data = [
            {"name": "Server Rack Unit 42U", "sku": "SRV-42U-001", "category": "HARDWARE", "unitPrice": 2500, "currentStock": 45, "companyId": company_ids[0] if company_ids else None, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Network Switch 48-Port", "sku": "NET-SW48-002", "category": "HARDWARE", "unitPrice": 890, "currentStock": 120, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "SSD 1TB NVMe", "sku": "STR-SSD1T-003", "category": "STORAGE", "unitPrice": 120, "currentStock": 500, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "RAM 32GB DDR5", "sku": "MEM-32G-004", "category": "COMPONENTS", "unitPrice": 85, "currentStock": 300, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "USB-C Cable 2m", "sku": "CBL-USBC-005", "category": "ACCESSORIES", "unitPrice": 12, "currentStock": 8, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Monitor 27\" 4K", "sku": "DSP-27K-006", "category": "HARDWARE", "unitPrice": 450, "currentStock": 0, "status": "DISCONTINUED", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Keyboard Mechanical", "sku": "INP-KB-007", "category": "ACCESSORIES", "unitPrice": 75, "currentStock": 60, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "UPS 1500VA", "sku": "PWR-UPS15-008", "category": "HARDWARE", "unitPrice": 320, "currentStock": 25, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        prod_ids = []
        for pr in prod_data:
            clean = {k: v for k, v in pr.items() if v is not None}
            pid = create(token, "product", clean)
            prod_ids.append(pid)
            if pid:
                inv_count += 1
                print(f"   ✓ Product: {pr['name']} ({pr['sku']})")

        # Stock Movements
        sm_data = [
            {"productId": prod_ids[0], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 20, "date": "2026-01-15T00:00:00Z", "reference": "PO-2026-001", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[0], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -5, "date": "2026-02-10T00:00:00Z", "reference": "SO-2026-012", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[1], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 50, "date": "2026-01-20T00:00:00Z", "reference": "PO-2026-002", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[2], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 200, "date": "2026-02-01T00:00:00Z", "reference": "PO-2026-003", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[2], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -30, "date": "2026-03-05T00:00:00Z", "reference": "SO-2026-025", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[3], "warehouseId": wh_ids[1] if len(wh_ids) > 1 and wh_ids[1] else wh_ids[0], "movementType": "IN", "quantity": 100, "date": "2026-02-15T00:00:00Z", "reference": "PO-2026-004", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[3], "warehouseId": wh_ids[1] if len(wh_ids) > 1 and wh_ids[1] else wh_ids[0], "movementType": "TRANSFER", "quantity": -20, "date": "2026-03-10T00:00:00Z", "reference": "TR-2026-001", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[4], "warehouseId": wh_ids[1] if len(wh_ids) > 1 and wh_ids[1] else wh_ids[0], "movementType": "IN", "quantity": 200, "date": "2026-01-10T00:00:00Z", "reference": "PO-2026-005", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[4], "warehouseId": wh_ids[1] if len(wh_ids) > 1 and wh_ids[1] else wh_ids[0], "movementType": "OUT", "quantity": -192, "date": "2026-03-20T00:00:00Z", "reference": "SO-2026-040", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[5], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 15, "date": "2026-01-05T00:00:00Z", "reference": "PO-2026-006", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[5], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -15, "date": "2026-03-25T00:00:00Z", "reference": "SO-2026-048", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[7], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 10, "date": "2026-03-01T00:00:00Z", "reference": "PO-2026-008", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for sm in sm_data:
            clean = {k: v for k, v in sm.items() if v is not None}
            smid = create(token, "stockMovement", clean)
            if smid:
                inv_count += 1
                print(f"   ✓ StockMovement: {sm['movementType']} {sm['quantity']} ({sm['reference']})")

        # Purchase Orders
        po_data = [
            {"orderNumber": "PO-2026-010", "supplierId": sup_ids[0] if sup_ids[0] else None, "total": 25000, "status": "RECEIVED", "orderDate": "2026-01-10T00:00:00Z", "expectedDate": "2026-01-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-011", "supplierId": sup_ids[1] if len(sup_ids) > 1 and sup_ids[1] else None, "total": 45000, "status": "CONFIRMED", "orderDate": "2026-03-20T00:00:00Z", "expectedDate": "2026-04-05T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-012", "supplierId": sup_ids[2] if len(sup_ids) > 2 and sup_ids[2] else None, "total": 18000, "status": "SUBMITTED", "orderDate": "2026-03-28T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-013", "supplierId": sup_ids[4] if len(sup_ids) > 4 and sup_ids[4] else None, "total": 3600, "status": "CONFIRMED", "orderDate": "2026-03-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for po in po_data:
            clean = {k: v for k, v in po.items() if v is not None}
            poid = create(token, "purchaseOrder", clean)
            if poid:
                inv_count += 1
                print(f"   ✓ PurchaseOrder: {po['orderNumber']} ({po['status']})")

        module_counts["Inventory"] = inv_count
        print(f"   Inventory seeding complete! ({inv_count} records)")
    else:
        print("\n⏭️  Inventory module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Document Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "document"):
        print("\n📄 Seeding Document module...")
        doc_count = 0

        # Folders
        folder_data = [
            {"name": "Contracts", "description": "Client and vendor contracts"},
            {"name": "Proposals", "description": "Sales proposals and RFP responses"},
            {"name": "Internal Policies", "description": "HR and company policies"},
        ]
        folder_ids = []
        for f in folder_data:
            clean = {k: v for k, v in f.items() if v is not None}
            fid = create(token, "folder", clean)
            folder_ids.append(fid)
            if fid:
                doc_count += 1
                print(f"   ✓ Folder: {f['name']}")

        # Documents
        doc_data = [
            {"title": "Acme Corp Master Services Agreement", "documentNumber": "DOC-2026-001", "revisionNumber": 2, "version": 2, "folderId": folder_ids[0] if folder_ids[0] else None, "status": "PUBLISHED", "classification": "CONFIDENTIAL", "companyId": company_ids[0] if company_ids else None, "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Nexus Financial SLA Agreement", "documentNumber": "DOC-2026-002", "revisionNumber": 1, "version": 1, "folderId": folder_ids[0] if folder_ids[0] else None, "status": "PUBLISHED", "classification": "CONFIDENTIAL", "companyId": company_ids[5] if len(company_ids) > 5 else None, "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "TechVision AI Proposal v2", "documentNumber": "DOC-2026-003", "revisionNumber": 2, "version": 2, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "DRAFT", "classification": "INTERNAL", "companyId": company_ids[1] if len(company_ids) > 1 else None, "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "CloudStack Migration Proposal", "documentNumber": "DOC-2026-004", "revisionNumber": 1, "version": 1, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "DRAFT", "classification": "INTERNAL", "companyId": company_ids[2] if len(company_ids) > 2 else None, "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Employee Handbook 2026", "documentNumber": "DOC-2026-005", "revisionNumber": 3, "version": 3, "folderId": folder_ids[2] if len(folder_ids) > 2 and folder_ids[2] else None, "status": "PUBLISHED", "classification": "INTERNAL", "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Information Security Policy", "documentNumber": "DOC-2026-006", "revisionNumber": 2, "version": 2, "folderId": folder_ids[2] if len(folder_ids) > 2 and folder_ids[2] else None, "status": "PUBLISHED", "classification": "RESTRICTED", "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Website Redesign Technical Spec", "documentNumber": "DOC-2026-007", "revisionNumber": 1, "version": 1, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "PUBLISHED", "classification": "INTERNAL", "projectId": proj_ids[0] if 'proj_ids' in dir() and proj_ids and proj_ids[0] else None, "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Vendor Evaluation Matrix", "documentNumber": "DOC-2026-008", "revisionNumber": 1, "version": 1, "folderId": folder_ids[0] if folder_ids[0] else None, "status": "DRAFT", "classification": "CONFIDENTIAL", "fileType": "XLSX", "createdBy": member_id, "modifiedBy": member_id},
        ]
        doc_ids = []
        for dc in doc_data:
            clean = {k: v for k, v in dc.items() if v is not None}
            did = create(token, "document", clean)
            doc_ids.append(did)
            if did:
                doc_count += 1
                print(f"   ✓ Document: {dc['title']}")

        # Approvals
        appr_data = [
            {"documentId": doc_ids[0], "approverId": member_id, "status": "APPROVED", "comments": "Reviewed by legal. All terms acceptable.", "date": "2026-02-10T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[1], "approverId": member_id, "status": "APPROVED", "comments": "SLA terms match our standard offering.", "date": "2026-01-25T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[3], "approverId": member_id, "status": "PENDING", "comments": "Waiting for pricing team review.", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[5], "approverId": member_id, "status": "APPROVED", "comments": "Updated to include new data protection clauses.", "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ap in appr_data:
            clean = {k: v for k, v in ap.items() if v is not None}
            apid = create(token, "documentApproval", clean)
            if apid:
                doc_count += 1
                print(f"   ✓ Approval: {ap['status']}")

        # Templates
        tmpl_data = [
            {"name": "Standard MSA Template", "description": "Master services agreement for enterprise clients", "category": "CONTRACT", "content": "This Master Services Agreement (MSA) is entered into by...", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Sales Proposal Template", "description": "Standard proposal format with pricing tables", "category": "PROPOSAL", "content": "# Proposal for {{company_name}}\n\n## Executive Summary\n...", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "NDA Template", "description": "Mutual non-disclosure agreement", "category": "LEGAL", "content": "This Mutual Non-Disclosure Agreement is made between...", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for tm in tmpl_data:
            clean = {k: v for k, v in tm.items() if v is not None}
            tid = create(token, "documentTemplate", clean)
            if tid:
                doc_count += 1
                print(f"   ✓ Template: {tm['name']}")

        module_counts["Document"] = doc_count
        print(f"   Document seeding complete! ({doc_count} records)")
    else:
        print("\n⏭️  Document module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Helpdesk Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "helpdesk"):
        print("\n🎫 Seeding Helpdesk module...")
        hd_count = 0

        # SLAs
        sla_data = [
            {"name": "Enterprise SLA", "responseTime": 1, "resolutionTime": 4, "priorityLevel": "URGENT"},
            {"name": "Standard SLA", "responseTime": 4, "resolutionTime": 24, "priorityLevel": "HIGH"},
            {"name": "Basic SLA", "responseTime": 8, "resolutionTime": 48, "priorityLevel": "MEDIUM"},
        ]
        sla_ids = []
        for sl in sla_data:
            clean = {k: v for k, v in sl.items() if v is not None}
            sid = create(token, "sla", clean)
            sla_ids.append(sid)
            if sid:
                hd_count += 1
                print(f"   ✓ SLA: {sl['name']}")

        # Tickets
        ticket_data = [
            {"title": "Cannot login after password reset", "description": "User reports 403 error after using the password reset flow. Cleared cookies, still failing.", "priority": "URGENT", "status": "IN_PROGRESS", "category": "BUG", "reporterId": person_ids[0] if person_ids else None, "assigneeId": member_id, "companyId": company_ids[0] if company_ids else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API rate limit exceeded unexpectedly", "description": "Getting 429 errors at ~500 req/min, well under the documented 1000 req/min limit.", "priority": "HIGH", "status": "OPEN", "category": "BUG", "reporterId": person_ids[7] if len(person_ids) > 7 else None, "assigneeId": member_id, "companyId": company_ids[7] if len(company_ids) > 7 else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Export to CSV missing columns", "description": "When exporting the contacts list, the 'company' and 'phone' columns are missing from the CSV.", "priority": "MEDIUM", "status": "OPEN", "category": "BUG", "reporterId": person_ids[2] if len(person_ids) > 2 else None, "assigneeId": member_id, "companyId": company_ids[2] if len(company_ids) > 2 else None, "slaId": sla_ids[1] if len(sla_ids) > 1 and sla_ids[1] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Request: Dark mode support", "description": "Would love to have a dark mode option for the dashboard. Our team works late hours.", "priority": "LOW", "status": "OPEN", "category": "FEATURE_REQUEST", "reporterId": person_ids[12] if len(person_ids) > 12 else None, "assigneeId": member_id, "companyId": company_ids[11] if len(company_ids) > 11 else None, "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Webhook delivery delays", "description": "Webhooks are arriving 30-45 minutes after the triggering event. Expected near real-time.", "priority": "HIGH", "status": "IN_PROGRESS", "category": "BUG", "reporterId": person_ids[8] if len(person_ids) > 8 else None, "assigneeId": member_id, "companyId": company_ids[8] if len(company_ids) > 8 else None, "slaId": sla_ids[1] if len(sla_ids) > 1 and sla_ids[1] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "SSO integration not working with Okta", "description": "SAML assertion validation fails. Works fine with Azure AD. Might be a cert issue.", "priority": "HIGH", "status": "WAITING", "category": "INTEGRATION", "reporterId": person_ids[5] if len(person_ids) > 5 else None, "assigneeId": member_id, "companyId": company_ids[5] if len(company_ids) > 5 else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Dashboard loading slowly", "description": "Main dashboard takes 8+ seconds to load. Was under 2 seconds last month.", "priority": "MEDIUM", "status": "RESOLVED", "category": "PERFORMANCE", "reporterId": person_ids[9] if len(person_ids) > 9 else None, "assigneeId": member_id, "companyId": company_ids[9] if len(company_ids) > 9 else None, "slaId": sla_ids[2] if len(sla_ids) > 2 and sla_ids[2] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Bulk import fails on 10K+ records", "description": "CSV import crashes browser tab when file has more than 10,000 rows.", "priority": "MEDIUM", "status": "OPEN", "category": "BUG", "reporterId": person_ids[3] if len(person_ids) > 3 else None, "assigneeId": member_id, "companyId": company_ids[3] if len(company_ids) > 3 else None, "slaId": sla_ids[2] if len(sla_ids) > 2 and sla_ids[2] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Request: Mobile app for iOS", "description": "Our field team needs mobile access. A native iOS app would be ideal.", "priority": "LOW", "status": "NEW", "category": "FEATURE_REQUEST", "reporterId": person_ids[7] if len(person_ids) > 7 else None, "companyId": company_ids[7] if len(company_ids) > 7 else None, "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Email notifications not received", "description": "No email notifications for the past 3 days. Checked spam folder. Nothing.", "priority": "HIGH", "status": "RESOLVED", "category": "BUG", "reporterId": person_ids[4] if len(person_ids) > 4 else None, "assigneeId": member_id, "companyId": company_ids[4] if len(company_ids) > 4 else None, "slaId": sla_ids[1] if len(sla_ids) > 1 and sla_ids[1] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for tk in ticket_data:
            clean = {k: v for k, v in tk.items() if v is not None}
            tid = create(token, "ticket", clean)
            if tid:
                hd_count += 1
                print(f"   ✓ Ticket: {tk['title'][:50]}")

        # KB Articles
        kb_data = [
            {"title": "Getting Started with BPMS", "content": "Welcome to BPMS! This guide covers initial setup, workspace configuration, and importing your first data...", "category": "GETTING_STARTED", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 1250, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API Authentication Guide", "content": "BPMS uses JWT-based authentication. Step 1: Get login token. Step 2: Exchange for access token...", "category": "API", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 820, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Troubleshooting SSO Configuration", "content": "Common SSO issues: 1. Certificate mismatch — ensure SHA256 signing. 2. Audience URI must match...", "category": "TROUBLESHOOTING", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 445, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Webhook Configuration Best Practices", "content": "Recommended patterns: Use retry logic with exponential backoff. Validate signatures. Set timeouts...", "category": "INTEGRATION", "status": "DRAFT", "classification": "INTERNAL", "viewCount": 120, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Data Import/Export Guide", "content": "Supported formats: CSV, JSON, XLSX. Max file size: 50MB. For large datasets, use the streaming API...", "category": "GUIDES", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 680, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for kb in kb_data:
            clean = {k: v for k, v in kb.items() if v is not None}
            kid = create(token, "knowledgeBase", clean)
            if kid:
                hd_count += 1
                print(f"   ✓ KnowledgeBase: {kb['title']}")

        # Feedback
        fb_data = [
            {"comment": "The visual workflow builder is exactly what we needed. Saves hours of manual config.", "rating": 5, "date": "2026-03-25T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Global search takes too long when we have 50K+ records. Would love ElasticSearch integration.", "rating": 3, "date": "2026-03-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "The getting started wizard was helpful but could use more video tutorials.", "rating": 4, "date": "2026-03-15T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Selecting 100+ records and editing a field should not require individual saves.", "rating": 2, "date": "2026-03-10T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Issue resolved within 30 minutes. Support engineer was knowledgeable and friendly.", "rating": 5, "date": "2026-03-05T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "The responsive design works but a dedicated mobile app would be much better for field teams.", "rating": 3, "date": "2026-03-01T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for fb in fb_data:
            clean = {k: v for k, v in fb.items() if v is not None}
            fid = create(token, "customerFeedback", clean)
            if fid:
                hd_count += 1
                print(f"   ✓ CustomerFeedback: rating {fb['rating']}")

        module_counts["Helpdesk"] = hd_count
        print(f"   Helpdesk seeding complete! ({hd_count} records)")
    else:
        print("\n⏭️  Helpdesk module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Procurement Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "procurement"):
        print("\n🛒 Seeding Procurement module...")
        proc_count = 0

        # Vendors
        vendor_data = [
            {"name": "Dell Technologies", "contactName": "Dell Sales", "contactEmail": "enterprise@dell.com", "contactPhone": "+1-800-624-9897", "address": "One Dell Way, Round Rock, TX 78682", "category": "HARDWARE", "rating": 4, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "AWS", "contactName": "AWS Sales", "contactEmail": "aws-sales@amazon.com", "contactPhone": "+1-206-266-4064", "address": "410 Terry Ave N, Seattle, WA 98109", "category": "CLOUD", "rating": 5, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Atlassian", "contactName": "Atlassian Sales", "contactEmail": "sales@atlassian.com", "contactPhone": "+1-415-701-1110", "address": "350 Bush St, San Francisco, CA 94104", "category": "SOFTWARE", "rating": 4, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "WeWork", "contactName": "WeWork Enterprise", "contactEmail": "enterprise@wework.com", "contactPhone": "+1-646-491-9060", "address": "115 W 18th St, New York, NY 10011", "category": "FACILITIES", "rating": 3, "status": "INACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Accenture", "contactName": "Accenture Consulting", "contactEmail": "consulting@accenture.com", "contactPhone": "+1-312-693-0161", "address": "161 N Clark St, Chicago, IL 60601", "category": "CONSULTING", "rating": 4, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        vendor_ids = []
        for v in vendor_data:
            clean = {k: v_val for k, v_val in v.items() if v_val is not None}
            vid = create(token, "vendor", clean)
            vendor_ids.append(vid)
            if vid:
                proc_count += 1
                print(f"   ✓ Vendor: {v['name']}")

        # Purchase Requests
        pr_data = [
            {"title": "Q2 Server Infrastructure", "description": "New servers for scaling backend services", "companyId": company_ids[0] if company_ids else None, "requesterId": member_id, "total": 85000, "status": "APPROVED", "requestDate": "2026-03-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Annual AWS Reserved Instances", "description": "Renew 3-year reserved instances for production workloads", "requesterId": member_id, "total": 156000, "status": "SUBMITTED", "requestDate": "2026-03-15T00:00:00Z", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Jira + Confluence licenses", "description": "50 seats for engineering and product teams", "requesterId": member_id, "total": 18000, "status": "APPROVED", "requestDate": "2026-02-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Office space expansion", "description": "Additional floor at WeWork for growing sales team", "companyId": company_ids[0] if company_ids else None, "requesterId": member_id, "total": 72000, "status": "SUBMITTED", "requestDate": "2026-03-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "ERP Integration Consulting", "description": "Accenture to assist with Nexus Financial ERP integration", "companyId": company_ids[5] if len(company_ids) > 5 else None, "projectId": proj_ids[1] if 'proj_ids' in dir() and len(proj_ids) > 1 and proj_ids[1] else None, "requesterId": member_id, "total": 240000, "status": "DRAFT", "requestDate": "2026-03-25T00:00:00Z", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Security scanning tools", "description": "Annual license for Snyk + CrowdStrike endpoint protection", "requesterId": member_id, "total": 32000, "status": "APPROVED", "requestDate": "2026-02-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for prq in pr_data:
            clean = {k: v for k, v in prq.items() if v is not None}
            prid = create(token, "purchaseRequest", clean)
            if prid:
                proc_count += 1
                print(f"   ✓ PurchaseRequest: {prq['title']}")

        # Contracts
        contract_data = [
            {"title": "AWS Enterprise Agreement 2026-2029", "vendorId": vendor_ids[1] if len(vendor_ids) > 1 and vendor_ids[1] else None, "startDate": "2026-01-01T00:00:00Z", "endDate": "2028-12-31T00:00:00Z", "value": 468000, "status": "ACTIVE", "classification": "CONFIDENTIAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Atlassian Annual Subscription", "vendorId": vendor_ids[2] if len(vendor_ids) > 2 and vendor_ids[2] else None, "startDate": "2026-01-15T00:00:00Z", "endDate": "2027-01-14T00:00:00Z", "value": 18000, "status": "ACTIVE", "classification": "INTERNAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Accenture SOW — ERP Integration", "vendorId": vendor_ids[4] if len(vendor_ids) > 4 and vendor_ids[4] else None, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-09-30T00:00:00Z", "value": 240000, "status": "DRAFT", "classification": "CONFIDENTIAL", "autoRenew": False, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Dell Hardware Maintenance", "vendorId": vendor_ids[0] if vendor_ids[0] else None, "startDate": "2026-01-01T00:00:00Z", "endDate": "2026-12-31T00:00:00Z", "value": 24000, "status": "ACTIVE", "classification": "INTERNAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ct in contract_data:
            clean = {k: v for k, v in ct.items() if v is not None}
            ctid = create(token, "contract", clean)
            if ctid:
                proc_count += 1
                print(f"   ✓ Contract: {ct['title']}")

        # RFQs
        rfq_data = [
            {"title": "Network Equipment Refresh", "description": "Replace aging switches and routers across 3 offices", "status": "SENT", "deadline": "2026-04-15T00:00:00Z", "itemsRequested": "48-port switches x10, core routers x3, patch panels x20", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Managed Security Services", "description": "24/7 SOC monitoring and incident response", "status": "SENT", "deadline": "2026-04-30T00:00:00Z", "itemsRequested": "24/7 SOC monitoring, incident response retainer, quarterly pen testing", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Office Furniture — New Floor", "description": "Standing desks, chairs, and meeting room furniture for 30 employees", "status": "DRAFT", "deadline": "2026-05-15T00:00:00Z", "itemsRequested": "Standing desks x30, ergonomic chairs x30, conference tables x4", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for rq in rfq_data:
            clean = {k: v for k, v in rq.items() if v is not None}
            rqid = create(token, "rfq", clean)
            if rqid:
                proc_count += 1
                print(f"   ✓ RFQ: {rq['title']}")

        module_counts["Procurement"] = proc_count
        print(f"   Procurement seeding complete! ({proc_count} records)")
    else:
        print("\n⏭️  Procurement module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Marketing Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "marketing"):
        print("\n📣 Seeding Marketing module...")
        mkt_count = 0

        # Campaigns
        camp_data = [
            {"name": "Q2 Product Launch", "description": "Multi-channel campaign for new workflow builder feature", "status": "ACTIVE", "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-05-31T00:00:00Z", "budget": 45000, "campaignType": "ADS", "companyId": company_ids[0] if company_ids else None, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Enterprise Webinar Series", "description": "Monthly webinars targeting enterprise prospects on compliance and security", "status": "ACTIVE", "startDate": "2026-03-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "budget": 15000, "campaignType": "EVENT", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "SEO Content Sprint", "description": "50 blog posts targeting high-intent keywords for organic traffic", "status": "ACTIVE", "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "budget": 20000, "campaignType": "SOCIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Partner Referral Program", "description": "Launch referral incentives for existing customers and partners", "status": "DRAFT", "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-07-31T00:00:00Z", "budget": 30000, "campaignType": "EMAIL", "companyId": company_ids[11] if len(company_ids) > 11 else None, "createdBy": member_id, "modifiedBy": member_id},
        ]
        camp_ids = []
        for cm in camp_data:
            clean = {k: v for k, v in cm.items() if v is not None}
            cid = create(token, "campaign", clean)
            camp_ids.append(cid)
            if cid:
                mkt_count += 1
                print(f"   ✓ Campaign: {cm['name']}")

        # Leads
        lead_data = [
            {"nameFirstName": "Alex", "nameLastName": "Rivera", "email": "alex.rivera@startup.io", "source": "WEBINAR", "status": "NEW", "score": 85, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Beth", "nameLastName": "Clarke", "email": "beth@enterprise.co", "source": "ORGANIC", "status": "CONTACTED", "score": 92, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Carlos", "nameLastName": "Mendez", "email": "carlos@bigcorp.com", "source": "REFERRAL", "status": "QUALIFIED", "score": 78, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Diana", "nameLastName": "Pham", "email": "diana.pham@techsg.com", "source": "CONTENT", "status": "NEW", "score": 65, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Erik", "nameLastName": "Johansson", "email": "erik@nordictech.se", "source": "WEBINAR", "status": "CONTACTED", "score": 88, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Fatima", "nameLastName": "Al-Hassan", "email": "fatima@gulftech.ae", "source": "PAID_ADS", "status": "QUALIFIED", "score": 72, "campaignId": camp_ids[0] if camp_ids[0] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Greg", "nameLastName": "Thomson", "email": "greg@finserv.com", "source": "ORGANIC", "status": "CONVERTED", "score": 95, "assignedTo": member_id, "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Hannah", "nameLastName": "Kim", "email": "hannah@healthplus.com", "source": "REFERRAL", "status": "NEW", "score": 70, "campaignId": camp_ids[3] if len(camp_ids) > 3 and camp_ids[3] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Ivan", "nameLastName": "Petrov", "email": "ivan@cloudeu.de", "source": "CONTENT", "status": "LOST", "score": 45, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Julia", "nameLastName": "Santos", "email": "julia@latamops.br", "source": "WEBINAR", "status": "CONTACTED", "score": 80, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        lead_ids = []
        for ld in lead_data:
            clean = {k: v for k, v in ld.items() if v is not None}
            lid = create(token, "lead", clean)
            lead_ids.append(lid)
            if lid:
                mkt_count += 1
                print(f"   ✓ Lead: {ld['nameFirstName']} {ld['nameLastName']} ({ld['status']})")

        # Email Templates
        et_data = [
            {"name": "Welcome Series — Day 1", "subject": "Welcome to BPMS — Let's get started!", "body": "Hi {{first_name}},\n\nWelcome to BPMS! Here are 3 things to do in your first 5 minutes...", "category": "ONBOARDING", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Product Update Newsletter", "subject": "What's new in BPMS — {{month}} {{year}}", "body": "Hi {{first_name}},\n\nHere's what we shipped this month:\n\n1. Workflow Builder\n2. Dark Mode\n3. ...", "category": "NEWSLETTER", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Re-engagement — Inactive User", "subject": "We miss you, {{first_name}}!", "body": "Hi {{first_name}},\n\nWe noticed you haven't logged in for 30 days. Here's what you're missing...", "category": "RETENTION", "status": "DRAFT", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for et in et_data:
            clean = {k: v for k, v in et.items() if v is not None}
            etid = create(token, "emailTemplate", clean)
            if etid:
                mkt_count += 1
                print(f"   ✓ EmailTemplate: {et['name']}")

        # Audiences
        aud_data = [
            {"name": "Enterprise Prospects", "description": "Companies with 200+ employees and $10M+ ARR", "criteria": "employees >= 200 AND arr >= 10000000", "size": 156, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Active Trial Users", "description": "Users who signed up in the last 14 days and completed onboarding", "criteria": "trial_age <= 14 AND onboarding_complete = true", "size": 42, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Churned Customers", "description": "Customers who cancelled in the last 90 days", "criteria": "status = cancelled AND cancel_date >= now() - 90d", "size": 18, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for au in aud_data:
            clean = {k: v for k, v in au.items() if v is not None}
            auid = create(token, "audience", clean)
            if auid:
                mkt_count += 1
                print(f"   ✓ Audience: {au['name']}")

        # Conversions
        conv_data = [
            {"leadId": lead_ids[6] if len(lead_ids) > 6 and lead_ids[6] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-02-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[6] if len(lead_ids) > 6 and lead_ids[6] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "PURCHASE", "value": 79, "date": "2026-03-01T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[0] if lead_ids[0] else None, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[1] if len(lead_ids) > 1 and lead_ids[1] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-20T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[4] if len(lead_ids) > 4 and lead_ids[4] else None, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "conversionType": "SUBSCRIPTION", "value": 0, "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[5] if len(lead_ids) > 5 and lead_ids[5] else None, "campaignId": camp_ids[0] if camp_ids[0] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-28T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[2] if len(lead_ids) > 2 and lead_ids[2] else None, "conversionType": "PURCHASE", "value": 0, "date": "2026-03-10T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[9] if len(lead_ids) > 9 and lead_ids[9] else None, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "conversionType": "SUBSCRIPTION", "value": 0, "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for cv in conv_data:
            clean = {k: v for k, v in cv.items() if v is not None}
            cvid = create(token, "conversion", clean)
            if cvid:
                mkt_count += 1
                print(f"   ✓ Conversion: {cv['conversionType']}")

        module_counts["Marketing"] = mkt_count
        print(f"   Marketing seeding complete! ({mkt_count} records)")
    else:
        print("\n⏭️  Marketing module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Final Summary
    # ══════════════════════════════════════════════════════════════
    print(f"\n{'='*60}")
    seed_workflows(token)

    print(f"Done! Created:")
    print(f"  CRM:")
    print(f"    {len([c for c in company_ids if c])} companies")
    print(f"    {len([p for p in person_ids if p])} people")
    print(f"    {len(OPPORTUNITIES_TEMPLATE)} opportunities")
    print(f"    {len(TASKS)} tasks")
    print(f"    {len(NOTES)} notes")
    for mod_name, mod_count in module_counts.items():
        print(f"  {mod_name}: {mod_count} records")
    total_crm = len([c for c in company_ids if c]) + len([p for p in person_ids if p]) + len(OPPORTUNITIES_TEMPLATE) + len(TASKS) + len(NOTES)
    total_modules = sum(module_counts.values())
    print(f"  ──────────────────────")
    print(f"  Total: {total_crm + total_modules} records")
    print(f"{'='*60}")

def seed_workflows(token):
    """Seed sample workflow definitions via /metadata endpoint."""
    print("\n  Seeding workflow definitions...")

    def meta_gql(query, variables=None):
        body = json.dumps({"query": query, "variables": variables or {}}).encode()
        headers = {"Content-Type": "application/json", "Authorization": f"Bearer {token}"}
        req = urllib.request.Request(f"{API}/metadata", body, headers)
        try:
            with urllib.request.urlopen(req) as resp:
                data = json.loads(resp.read())
                if "errors" in data:
                    print(f"    WF error: {data['errors'][0]['message']}")
                    return None
                return data.get("data")
        except urllib.error.HTTPError as e:
            print(f"    WF HTTP {e.code}: {e.read().decode()[:200]}")
            return None

    WORKFLOWS = [
        # ── CRM (3) ─────────────────────────────────────
        {
            "name": "Opportunity Won → Quote → Invoice",
            "description": "When opportunity stage changes to WON, create a Quote, then after approval generate an Invoice",
            "moduleName": "crm",
            "triggerType": "fieldChanged",
            "triggerConfig": {"objectName": "opportunity", "fieldName": "stage", "toValue": "WON"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "fieldChanged", "data": {"objectName": "opportunity", "fieldName": "stage", "toValue": "WON"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "createRecord", "data": {"objectName": "quote", "fields": {"opportunityId": "{{record.id}}", "companyId": "{{record.companyId}}", "status": "DRAFT", "totalAmount": "{{record.amount}}"}}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve quote for {{record.name}}", "vi": "Phê duyệt báo giá cho {{record.name}}"}}, "position": {"x": 250, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "invoice", "fields": {"quoteId": "{{var.a1.id}}", "companyId": "{{record.companyId}}", "totalAmount": "{{record.amount}}", "status": "DRAFT", "paymentTerms": "NET_30"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Invoice created for {{record.name}} — ${{record.amount}}", "vi": "Hóa đơn đã tạo cho {{record.name}} — ${{record.amount}}"}}, "position": {"x": 250, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "h1"},
                    {"id": "e3", "source": "h1", "target": "a2"},
                    {"id": "e4", "source": "a2", "target": "a3"},
                ]
            },
        },
        {
            "name": "High-Value Deal Escalation",
            "description": "When opportunity amount > $100K, require VP approval and notify sales director",
            "moduleName": "crm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "opportunity"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "opportunity"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "amount", "operator": "gt", "value": "100000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP Approval: {{record.name}} (${{record.amount}})", "vi": "Phê duyệt VP: {{record.name}} (${{record.amount}})"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Follow up on {{record.name}}", "vi": "Theo dõi {{record.name}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "high"}, "position": {"x": 400, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "High-value deal: {{record.name}} — ${{record.amount}} needs VP approval", "vi": "Hợp đồng lớn: {{record.name}} — ${{record.amount}} cần VP phê duyệt"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "New opportunity assigned: {{record.name}}", "vi": "Cơ hội mới được giao: {{record.name}}"}}, "position": {"x": 400, "y": 500}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "a1", "sourceHandle": "false"},
                    {"id": "e4", "source": "h1", "target": "a2"},
                    {"id": "e5", "source": "a1", "target": "a3"},
                ]
            },
        },
        {
            "name": "Lead Qualification & Conversion",
            "description": "When lead score exceeds threshold, auto-qualify and create CRM opportunity",
            "moduleName": "crm",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "lead"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "lead"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "score", "operator": "gte", "value": "80"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "lead", "fields": {"status": "QUALIFIED"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "opportunity", "fields": {"name": "{{record.name}} — Converted Lead", "stage": "INCOMING", "companyId": "{{record.companyId}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Lead {{record.name}} qualified (score: {{record.score}}) — opportunity created", "vi": "Khách hàng tiềm năng {{record.name}} đạt chuẩn (điểm: {{record.score}}) — cơ hội đã tạo"}}, "position": {"x": 100, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "a1", "target": "a2"},
                    {"id": "e4", "source": "a2", "target": "a3"},
                ]
            },
        },
        # ── HRM (2) ──────────────────────────────────────
        {
            "name": "Leave Request → Manager Approval → Balance Update",
            "description": "Route leave through manager (from employee.managerId), update status, notify employee",
            "moduleName": "hrm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "leaveRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "leaveRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "v1", "type": "validate", "data": {"rules": [{"field": "startDate", "operator": "is_not_null"}, {"field": "endDate", "operator": "is_not_null"}]}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 72, "title": {"en": "Leave request: {{record.reason}} ({{record.startDate}} to {{record.endDate}})", "vi": "Đơn nghỉ phép: {{record.reason}} ({{record.startDate}} đến {{record.endDate}})"}}, "position": {"x": 250, "y": 350}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "leaveRequest", "fields": {"status": "Approved"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Your leave request has been approved: {{record.reason}}", "vi": "Đơn nghỉ phép đã được duyệt: {{record.reason}}"}}, "position": {"x": 100, "y": 650}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "leaveRequest", "fields": {"status": "Rejected"}}, "position": {"x": 400, "y": 500}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Your leave request was rejected: {{record.reason}}", "vi": "Đơn nghỉ phép bị từ chối: {{record.reason}}"}}, "position": {"x": 400, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "v1"},
                    {"id": "e2", "source": "v1", "target": "h1"},
                    {"id": "e3", "source": "h1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e4", "source": "h1", "target": "a3", "sourceHandle": "false"},
                    {"id": "e5", "source": "a1", "target": "a2"},
                    {"id": "e6", "source": "a3", "target": "a4"},
                ]
            },
        },
        {
            "name": "Employee Onboarding Checklist",
            "description": "New employee → parallel onboarding tasks → performance review at 90 days",
            "moduleName": "hrm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "employee"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "employee"}, "position": {"x": 250, "y": 50}},
                    {"id": "p1", "type": "parallel", "data": {}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Setup workstation for {{record.name}}", "vi": "Chuẩn bị máy tính cho {{record.name}}"}, "assignTo": "specific_user", "dueInDays": 2, "priority": "high"}, "position": {"x": 50, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Create accounts for {{record.name}}", "vi": "Tạo tài khoản cho {{record.name}}"}, "assignTo": "specific_user", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 250, "y": 350}},
                    {"id": "a3", "type": "createTask", "data": {"title": {"en": "Schedule orientation for {{record.name}}", "vi": "Lên lịch định hướng cho {{record.name}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "normal"}, "position": {"x": 450, "y": 350}},
                    {"id": "w1", "type": "timer", "data": {"hours": 2160, "description": "Wait 90 days for probation review"}, "position": {"x": 250, "y": 500}},
                    {"id": "a4", "type": "createRecord", "data": {"objectName": "performanceReview", "fields": {"employeeId": "{{record.id}}", "period": "Probation (90 days)", "status": "DRAFT"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a5", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "90-day probation review due for {{record.name}}", "vi": "Đánh giá thử việc 90 ngày cho {{record.name}}"}}, "position": {"x": 250, "y": 800}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "p1"},
                    {"id": "e2", "source": "p1", "target": "a1"},
                    {"id": "e3", "source": "p1", "target": "a2"},
                    {"id": "e4", "source": "p1", "target": "a3"},
                    {"id": "e5", "source": "a2", "target": "w1"},
                    {"id": "e6", "source": "w1", "target": "a4"},
                    {"id": "e7", "source": "a4", "target": "a5"},
                ]
            },
        },
        # ── Project (2) ──────────────────────────────────
        {
            "name": "Critical Issue Escalation",
            "description": "New issue → if CRITICAL priority → escalate to PM + create urgent task, else assign normally",
            "moduleName": "project",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "issue"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "issue"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "priority", "operator": "eq", "value": "CRITICAL"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "URGENT: {{record.title}}", "vi": "KHẨN CẤP: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "CRITICAL issue: {{record.title}} — immediate attention needed", "vi": "Vấn đề NGHIÊM TRỌNG: {{record.title}} — cần xử lý ngay"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "createTask", "data": {"title": {"en": "Resolve: {{record.title}}", "vi": "Xử lý: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 5, "priority": "normal"}, "position": {"x": 400, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "a3", "sourceHandle": "false"},
                    {"id": "e4", "source": "a1", "target": "a2"},
                ]
            },
        },
        {
            "name": "Change Request Impact Assessment",
            "description": "Change request → validate → if high impact needs VP approval, else manager approval → implement",
            "moduleName": "project",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "changeRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "changeRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "v1", "type": "validate", "data": {"rules": [{"field": "title", "operator": "is_not_null"}]}, "position": {"x": 250, "y": 200}},
                    {"id": "c1", "type": "condition", "data": {"field": "impact", "operator": "eq", "value": "HIGH"}, "position": {"x": 250, "y": 350}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP: Approve high-impact change: {{record.title}}", "vi": "VP: Duyệt thay đổi lớn: {{record.title}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve change: {{record.title}}", "vi": "Duyệt thay đổi: {{record.title}}"}}, "position": {"x": 400, "y": 500}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "changeRequest", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Implement change: {{record.title}}", "vi": "Triển khai thay đổi: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 7, "priority": "high"}, "position": {"x": 250, "y": 800}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "v1"},
                    {"id": "e2", "source": "v1", "target": "c1"},
                    {"id": "e3", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e4", "source": "c1", "target": "h2", "sourceHandle": "false"},
                    {"id": "e5", "source": "h1", "target": "a1"},
                    {"id": "e6", "source": "h2", "target": "a1"},
                    {"id": "e7", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Finance (2) ──────────────────────────────────
        {
            "name": "Invoice Approval → Journal Entry",
            "description": "Invoice created → if > $10K needs finance director approval → create journal entry → notify",
            "moduleName": "finance",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "invoice"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "invoice"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "totalAmount", "operator": "gt", "value": "10000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Approve invoice {{record.invoiceNumber}} — ${{record.totalAmount}}", "vi": "Duyệt hóa đơn {{record.invoiceNumber}} — ${{record.totalAmount}}"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a0", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "invoice", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a1", "type": "createRecord", "data": {"objectName": "journalEntry", "fields": {"description": "Invoice {{record.invoiceNumber}}", "invoiceId": "{{record.id}}", "status": "POSTED", "totalDebit": "{{record.totalAmount}}", "totalCredit": "{{record.totalAmount}}"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Invoice {{record.invoiceNumber}} approved and posted — ${{record.totalAmount}}", "vi": "Hóa đơn {{record.invoiceNumber}} đã duyệt và ghi sổ — ${{record.totalAmount}}"}}, "position": {"x": 250, "y": 800}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "a0", "sourceHandle": "false"},
                    {"id": "e4", "source": "h1", "target": "a0"},
                    {"id": "e5", "source": "a0", "target": "a1"},
                    {"id": "e6", "source": "a1", "target": "a2"},
                ]
            },
        },
        {
            "name": "Expense Report Approval Chain",
            "description": "Expense → validate → if > $5K manager + finance approval, else manager only → journal entry",
            "moduleName": "finance",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "expense"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "expense"}, "position": {"x": 250, "y": 50}},
                    {"id": "v1", "type": "validate", "data": {"rules": [{"field": "amount", "operator": "gt", "value": "0"}]}, "position": {"x": 250, "y": 200}},
                    {"id": "c1", "type": "condition", "data": {"field": "amount", "operator": "gt", "value": "5000"}, "position": {"x": 250, "y": 350}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Manager: Approve expense ${{record.amount}} — {{record.category}}", "vi": "Quản lý: Duyệt chi phí ${{record.amount}} — {{record.category}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Finance: Approve large expense ${{record.amount}}", "vi": "Tài chính: Duyệt chi phí lớn ${{record.amount}}"}}, "position": {"x": 100, "y": 650}},
                    {"id": "h3", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve expense ${{record.amount}} — {{record.category}}", "vi": "Duyệt chi phí ${{record.amount}} — {{record.category}}"}}, "position": {"x": 400, "y": 500}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "expense", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 800}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "journalEntry", "fields": {"description": "Expense: {{record.category}}", "expenseId": "{{record.id}}", "status": "POSTED", "totalDebit": "{{record.amount}}", "totalCredit": "{{record.amount}}"}}, "position": {"x": 250, "y": 950}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "v1"},
                    {"id": "e2", "source": "v1", "target": "c1"},
                    {"id": "e3", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e4", "source": "c1", "target": "h3", "sourceHandle": "false"},
                    {"id": "e5", "source": "h1", "target": "h2"},
                    {"id": "e6", "source": "h2", "target": "a1"},
                    {"id": "e7", "source": "h3", "target": "a1"},
                    {"id": "e8", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Inventory (2) ────────────────────────────────
        {
            "name": "Low Stock Auto-Reorder",
            "description": "Stock movement → check if product below reorder point → create purchase order automatically",
            "moduleName": "inventory",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "stockMovement"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "stockMovement"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "Stock movement: {{record.quantity}} units — {{record.reference}}", "vi": "Nhập xuất kho: {{record.quantity}} đơn vị — {{record.reference}}"}}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Review stock levels after movement: {{record.reference}}", "vi": "Kiểm tra tồn kho sau nhập xuất: {{record.reference}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "normal"}, "position": {"x": 250, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "a2"},
                ]
            },
        },
        {
            "name": "Purchase Order → Receive → Update Stock",
            "description": "PO approved → create task for receiving → notify warehouse",
            "moduleName": "inventory",
            "triggerType": "fieldChanged",
            "triggerConfig": {"objectName": "purchaseOrder", "fieldName": "status", "toValue": "CONFIRMED"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "fieldChanged", "data": {"objectName": "purchaseOrder", "fieldName": "status"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Receive goods for PO {{record.orderNumber}}", "vi": "Nhận hàng cho đơn {{record.orderNumber}}"}, "assignTo": "record_owner", "dueInDays": 5, "priority": "high"}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "PO {{record.orderNumber}} confirmed — expect delivery by {{record.expectedDate}}", "vi": "Đơn hàng {{record.orderNumber}} xác nhận — chờ giao hàng trước {{record.expectedDate}}"}}, "position": {"x": 250, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Document (1) ─────────────────────────────────
        {
            "name": "Document Review & Approval Chain",
            "description": "Document submitted → validate classification → approval → update status → schedule next review",
            "moduleName": "document",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "documentApproval"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "documentApproval"}, "position": {"x": 250, "y": 50}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 72, "title": {"en": "Review document: {{record.title}}", "vi": "Xem xét tài liệu: {{record.title}}"}}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "documentApproval", "fields": {"status": "Approved"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Document approved: {{record.title}}", "vi": "Tài liệu đã duyệt: {{record.title}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "documentApproval", "fields": {"status": "Rejected"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Document rejected: {{record.title}} — please revise", "vi": "Tài liệu bị từ chối: {{record.title}} — vui lòng sửa"}}, "position": {"x": 400, "y": 500}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "h1"},
                    {"id": "e2", "source": "h1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "h1", "target": "a3", "sourceHandle": "false"},
                    {"id": "e4", "source": "a1", "target": "a2"},
                    {"id": "e5", "source": "a3", "target": "a4"},
                ]
            },
        },
        # ── Helpdesk (2) ─────────────────────────────────
        {
            "name": "Ticket Triage & SLA Assignment",
            "description": "New ticket → auto-assign → if critical set urgent SLA → else normal SLA → notify assignee",
            "moduleName": "helpdesk",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "ticket"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "ticket"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "priority", "operator": "eq", "value": "CRITICAL"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "URGENT: {{record.title}}", "vi": "KHẨN CẤP: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Respond to: {{record.title}}", "vi": "Phản hồi: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "normal"}, "position": {"x": 400, "y": 350}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "New ticket assigned: {{record.title}} ({{record.priority}})", "vi": "Phiếu mới được giao: {{record.title}} ({{record.priority}})"}}, "position": {"x": 250, "y": 500}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "a2", "sourceHandle": "false"},
                    {"id": "e4", "source": "a1", "target": "a3"},
                    {"id": "e5", "source": "a2", "target": "a3"},
                ]
            },
        },
        {
            "name": "Ticket Resolved → Satisfaction Survey",
            "description": "When ticket resolved → wait 24h → create satisfaction survey task",
            "moduleName": "helpdesk",
            "triggerType": "fieldChanged",
            "triggerConfig": {"objectName": "ticket", "fieldName": "status", "toValue": "RESOLVED"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "fieldChanged", "data": {"objectName": "ticket", "fieldName": "status"}, "position": {"x": 250, "y": 50}},
                    {"id": "w1", "type": "timer", "data": {"hours": 24, "description": "Wait 24 hours before sending survey"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Send satisfaction survey for: {{record.title}}", "vi": "Gửi khảo sát hài lòng cho: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 2, "priority": "normal"}, "position": {"x": 250, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Your ticket '{{record.title}}' has been resolved. How was your experience?", "vi": "Phiếu hỗ trợ '{{record.title}}' đã được giải quyết. Trải nghiệm của bạn thế nào?"}}, "position": {"x": 250, "y": 500}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "w1"},
                    {"id": "e2", "source": "w1", "target": "a1"},
                    {"id": "e3", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Procurement (2) ──────────────────────────────
        {
            "name": "Purchase Request → Approval → Create PO",
            "description": "PR created → validate → condition on amount → approval chain → create PO in inventory → notify vendor",
            "moduleName": "procurement",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "purchaseRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "purchaseRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "v1", "type": "validate", "data": {"rules": [{"field": "totalAmount", "operator": "gt", "value": "0"}]}, "position": {"x": 250, "y": 200}},
                    {"id": "c1", "type": "condition", "data": {"field": "totalAmount", "operator": "gt", "value": "10000"}, "position": {"x": 250, "y": 350}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP: Approve PR ${{record.totalAmount}} — {{record.title}}", "vi": "VP: Duyệt yêu cầu mua ${{record.totalAmount}} — {{record.title}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve PR ${{record.totalAmount}} — {{record.title}}", "vi": "Duyệt yêu cầu mua ${{record.totalAmount}} — {{record.title}}"}}, "position": {"x": 400, "y": 500}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "purchaseRequest", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "purchaseOrder", "fields": {"purchaseRequestId": "{{record.id}}", "status": "DRAFT", "lineItems": "{{record.lineItems}}"}}, "position": {"x": 250, "y": 800}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "PR approved — PO created for {{record.title}}", "vi": "Yêu cầu mua đã duyệt — đơn hàng đã tạo cho {{record.title}}"}}, "position": {"x": 250, "y": 950}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "v1"},
                    {"id": "e2", "source": "v1", "target": "c1"},
                    {"id": "e3", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e4", "source": "c1", "target": "h2", "sourceHandle": "false"},
                    {"id": "e5", "source": "h1", "target": "a1"},
                    {"id": "e6", "source": "h2", "target": "a1"},
                    {"id": "e7", "source": "a1", "target": "a2"},
                    {"id": "e8", "source": "a2", "target": "a3"},
                ]
            },
        },
        {
            "name": "Contract Expiry Alert & Renewal",
            "description": "Contract updated → check if near expiry → create renewal task → notify procurement",
            "moduleName": "procurement",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "contract"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "contract"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Review contract: {{record.title}}", "vi": "Xem xét hợp đồng: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 14, "priority": "normal"}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Contract {{record.title}} updated — review renewal terms", "vi": "Hợp đồng {{record.title}} cập nhật — kiểm tra gia hạn"}}, "position": {"x": 250, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Marketing (2) ────────────────────────────────
        {
            "name": "Campaign Launch → Approval → Activate",
            "description": "New campaign → parallel prep tasks → manager approval → activate campaign → track",
            "moduleName": "marketing",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "campaign"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "campaign"}, "position": {"x": 250, "y": 50}},
                    {"id": "p1", "type": "parallel", "data": {}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Review content for {{record.name}}", "vi": "Xem xét nội dung cho {{record.name}}"}, "assignTo": "creator", "dueInDays": 2, "priority": "high"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Setup tracking for {{record.name}}", "vi": "Cài đặt theo dõi cho {{record.name}}"}, "assignTo": "creator", "dueInDays": 3, "priority": "normal"}, "position": {"x": 400, "y": 350}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Approve campaign: {{record.name}}", "vi": "Duyệt chiến dịch: {{record.name}}"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "campaign", "fields": {"status": "Active"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Campaign {{record.name}} is now live!", "vi": "Chiến dịch {{record.name}} đã bắt đầu!"}}, "position": {"x": 250, "y": 800}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "p1"},
                    {"id": "e2", "source": "p1", "target": "a1"},
                    {"id": "e3", "source": "p1", "target": "a2"},
                    {"id": "e4", "source": "a1", "target": "h1"},
                    {"id": "e5", "source": "h1", "target": "a3"},
                    {"id": "e6", "source": "a3", "target": "a4"},
                ]
            },
        },
        {
            "name": "Lead Score → Qualify → Convert to Opportunity",
            "description": "Lead updated → if score ≥ 80 auto-qualify → create opportunity → notify sales",
            "moduleName": "marketing",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "lead"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "lead"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "score", "operator": "gte", "value": "80"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "lead", "fields": {"status": "QUALIFIED"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "opportunity", "fields": {"name": "Lead: {{record.name}}", "stage": "INCOMING"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "lead", "fields": {"convertedOpportunityId": "{{var.a2.id}}"}}, "position": {"x": 100, "y": 650}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Lead {{record.name}} qualified (score {{record.score}}) — opportunity created", "vi": "Khách hàng tiềm năng {{record.name}} đạt chuẩn (điểm {{record.score}}) — cơ hội đã tạo"}}, "position": {"x": 100, "y": 800}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "a1", "target": "a2"},
                    {"id": "e4", "source": "a2", "target": "a3"},
                    {"id": "e5", "source": "a3", "target": "a4"},
                ]
            },
        },
    ]

    create_mutation = 'mutation($input: CreateWorkflowInput!) { createWorkflow(input: $input) { id name } }'
    activate_mutation = 'mutation($id: UUID!, $input: UpdateWorkflowInput!) { updateWorkflow(id: $id, input: $input) { id status } }'

    count = 0
    for wf in WORKFLOWS:
        r = meta_gql(create_mutation, {"input": wf})
        if r:
            wf_id = r.get("createWorkflow", {}).get("id")
            if wf_id:
                meta_gql(activate_mutation, {"id": wf_id, "input": {"status": "active"}})
                count += 1
                print(f"    Created: {wf['name']} (active)")
    print(f"    Total: {count} workflows")


if __name__ == "__main__":
    main()
