#!/usr/bin/env python3
"""Seed realistic mock data for BPMS — Vietnam market 2026.

Theme: VietTech Solutions, a mid-size Vietnamese tech company in HCMC
building AI-powered B2B SaaS products for Vietnamese + ASEAN clients.

Target: ~400 records across all modules.
Currency: VND (Vietnamese Dong).
"""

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
    d = gql('mutation($email:String!,$password:String!){getLoginTokenFromCredentials(email:$email,password:$password){loginToken{token}}}',
            {"email": EMAIL, "password": PASSWORD})
    if not d:
        sys.exit("Login failed at step 1")
    lt = d["getLoginTokenFromCredentials"]["loginToken"]["token"]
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
        if "id" in result:
            return result["id"]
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
    d = meta_gql('{ objects { edges { node { id moduleName } } } }', token=token)
    if d and "objects" in d:
        for edge in d["objects"].get("edges", []):
            if edge.get("node", {}).get("moduleName") == module_name:
                return True
    return False

def get_member_id(token):
    d = gql('{ member { edges { node { id } } } }', token=token)
    if d and "member" in d:
        edges = d["member"].get("edges", [])
        if edges:
            return edges[0]["node"]["id"]
    return None

# ── CRM Data ──────────────────────────────────────────────────

COMPANIES = [
    {"name": "FPT Software", "domainName": "fpt-software.com", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "17 Duy Tan, Cau Giay", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 28000, "annualRecurringRevenue": 500000000000, "idealCustomerProfile": True},
    {"name": "VNG Corporation", "domainName": "vng.com.vn", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "182 Le Dai Hanh, Q.11", "addressState": "HCMC", "addressPostcode": "70000", "employees": 3500, "annualRecurringRevenue": 200000000000, "idealCustomerProfile": True},
    {"name": "Viettel Digital", "domainName": "viettel.com.vn", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "1 Giang Van Minh, Ba Dinh", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 5000, "annualRecurringRevenue": 800000000000, "idealCustomerProfile": True},
    {"name": "MoMo", "domainName": "momo.vn", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "285 CMT8, Q.10", "addressState": "HCMC", "addressPostcode": "70000", "employees": 2000, "annualRecurringRevenue": 150000000000, "idealCustomerProfile": True},
    {"name": "Tiki", "domainName": "tiki.vn", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "52 Ut Tich, Tan Binh", "addressState": "HCMC", "addressPostcode": "70000", "employees": 3000, "annualRecurringRevenue": 120000000000, "idealCustomerProfile": False},
    {"name": "VNPay", "domainName": "vnpay.vn", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "22 Lang Ha, Dong Da", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 1500, "annualRecurringRevenue": 180000000000, "idealCustomerProfile": True},
    {"name": "Sendo", "domainName": "sendo.vn", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "97A Nguyen Van Troi, Phu Nhuan", "addressState": "HCMC", "addressPostcode": "70000", "employees": 800, "annualRecurringRevenue": 60000000000, "idealCustomerProfile": False},
    {"name": "Techcombank", "domainName": "techcombank.com.vn", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "191 Ba Trieu, Hai Ba Trung", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 12000, "annualRecurringRevenue": 2000000000000, "idealCustomerProfile": True},
    {"name": "Vingroup Technology", "domainName": "vingroup.net", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "7 Bang Lang 1, Vinhomes Riverside", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 8000, "annualRecurringRevenue": 1500000000000, "idealCustomerProfile": True},
    {"name": "VNPT IT", "domainName": "vnpt-it.vn", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "57 Huynh Thuc Khang, Dong Da", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 4000, "annualRecurringRevenue": 300000000000, "idealCustomerProfile": True},
    {"name": "CMC Corporation", "domainName": "cmc.com.vn", "addressCity": "Ha Noi", "addressCountry": "Vietnam", "addressStreet1": "11 Duy Tan, Cau Giay", "addressState": "Ha Noi", "addressPostcode": "100000", "employees": 3800, "annualRecurringRevenue": 250000000000, "idealCustomerProfile": False},
    {"name": "NashTech", "domainName": "nashtechglobal.com", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "Etown Central, 11 Doan Van Bo, Q.4", "addressState": "HCMC", "addressPostcode": "70000", "employees": 2500, "annualRecurringRevenue": 100000000000, "idealCustomerProfile": True},
    {"name": "Axon Active", "domainName": "axonactive.com", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "186 Nguyen Thi Minh Khai, Q.3", "addressState": "HCMC", "addressPostcode": "70000", "employees": 600, "annualRecurringRevenue": 40000000000, "idealCustomerProfile": False},
    {"name": "KMS Technology", "domainName": "kms-technology.com", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "295 Nguyen Tat Thanh, Q.4", "addressState": "HCMC", "addressPostcode": "70000", "employees": 1800, "annualRecurringRevenue": 90000000000, "idealCustomerProfile": True},
    {"name": "Saigon Technology", "domainName": "saigontechnology.com", "addressCity": "Ho Chi Minh City", "addressCountry": "Vietnam", "addressStreet1": "113 Nguyen Van Thu, Q.1", "addressState": "HCMC", "addressPostcode": "70000", "employees": 400, "annualRecurringRevenue": 25000000000, "idealCustomerProfile": False},
]

PEOPLE_TEMPLATE = [
    {"nameFirstName": "Nguyen", "nameLastName": "Minh Tuan", "emailsPrimaryEmail": "tuan.nguyen@fpt-software.com", "phonePrimaryPhoneNumber": "+84-24-7300-7300", "city": "Ha Noi", "jobTitle": "VP Engineering", "linkedinUrl": "https://linkedin.com/in/nguyenminhtuan", "avatarUrl": "https://i.pravatar.cc/150?u=tuan", "companyIdx": 0},
    {"nameFirstName": "Tran", "nameLastName": "Thi Mai", "emailsPrimaryEmail": "mai.tran@vng.com.vn", "phonePrimaryPhoneNumber": "+84-28-3620-2000", "city": "Ho Chi Minh City", "jobTitle": "CTO", "linkedinUrl": "https://linkedin.com/in/tranthimai", "avatarUrl": "https://i.pravatar.cc/150?u=mai", "companyIdx": 1},
    {"nameFirstName": "Le", "nameLastName": "Hoang Nam", "emailsPrimaryEmail": "nam.le@viettel.com.vn", "phonePrimaryPhoneNumber": "+84-24-6255-6789", "city": "Ha Noi", "jobTitle": "Head of Digital Transformation", "linkedinUrl": "https://linkedin.com/in/lehoangnam", "avatarUrl": "https://i.pravatar.cc/150?u=nam", "companyIdx": 2},
    {"nameFirstName": "Pham", "nameLastName": "Duc Anh", "emailsPrimaryEmail": "anh.pham@momo.vn", "phonePrimaryPhoneNumber": "+84-28-7108-8888", "city": "Ho Chi Minh City", "jobTitle": "Product Director", "avatarUrl": "https://i.pravatar.cc/150?u=ducanh", "companyIdx": 3},
    {"nameFirstName": "Hoang", "nameLastName": "Thi Lan", "emailsPrimaryEmail": "lan.hoang@tiki.vn", "phonePrimaryPhoneNumber": "+84-28-7308-5200", "city": "Ho Chi Minh City", "jobTitle": "CEO", "linkedinUrl": "https://linkedin.com/in/hoangthilan", "avatarUrl": "https://i.pravatar.cc/150?u=lan", "companyIdx": 4},
    {"nameFirstName": "Vo", "nameLastName": "Thanh Son", "emailsPrimaryEmail": "son.vo@vnpay.vn", "phonePrimaryPhoneNumber": "+84-24-3775-8888", "city": "Ha Noi", "jobTitle": "CFO", "avatarUrl": "https://i.pravatar.cc/150?u=son", "companyIdx": 5},
    {"nameFirstName": "Do", "nameLastName": "Thi Huong", "emailsPrimaryEmail": "huong.do@sendo.vn", "phonePrimaryPhoneNumber": "+84-28-3845-6789", "city": "Ho Chi Minh City", "jobTitle": "Head of Marketplace", "linkedinUrl": "https://linkedin.com/in/dothihuong", "avatarUrl": "https://i.pravatar.cc/150?u=huong", "companyIdx": 6},
    {"nameFirstName": "Bui", "nameLastName": "Quang Huy", "emailsPrimaryEmail": "huy.bui@techcombank.com.vn", "phonePrimaryPhoneNumber": "+84-24-3944-6789", "city": "Ha Noi", "jobTitle": "VP Digital Banking", "avatarUrl": "https://i.pravatar.cc/150?u=huy", "companyIdx": 7},
    {"nameFirstName": "Dang", "nameLastName": "Minh Khoa", "emailsPrimaryEmail": "khoa.dang@vingroup.net", "phonePrimaryPhoneNumber": "+84-24-3974-9999", "city": "Ha Noi", "jobTitle": "Director of Technology", "linkedinUrl": "https://linkedin.com/in/dangminhkhoa", "avatarUrl": "https://i.pravatar.cc/150?u=khoa", "companyIdx": 8},
    {"nameFirstName": "Ngo", "nameLastName": "Van Dat", "emailsPrimaryEmail": "dat.ngo@vnpt-it.vn", "phonePrimaryPhoneNumber": "+84-24-3564-1234", "city": "Ha Noi", "jobTitle": "IT Director", "avatarUrl": "https://i.pravatar.cc/150?u=dat", "companyIdx": 9},
    {"nameFirstName": "Nguyen", "nameLastName": "Thi Ngoc", "emailsPrimaryEmail": "ngoc.nguyen@cmc.com.vn", "phonePrimaryPhoneNumber": "+84-24-3795-1234", "city": "Ha Noi", "jobTitle": "Solutions Architect", "avatarUrl": "https://i.pravatar.cc/150?u=ngoc", "companyIdx": 10},
    {"nameFirstName": "Tran", "nameLastName": "Van Binh", "emailsPrimaryEmail": "binh.tran@nashtechglobal.com", "phonePrimaryPhoneNumber": "+84-28-3825-6789", "city": "Ho Chi Minh City", "jobTitle": "Delivery Manager", "linkedinUrl": "https://linkedin.com/in/tranvanbinh", "avatarUrl": "https://i.pravatar.cc/150?u=binh", "companyIdx": 11},
    {"nameFirstName": "Le", "nameLastName": "Thi Phuong", "emailsPrimaryEmail": "phuong.le@axonactive.com", "phonePrimaryPhoneNumber": "+84-28-3820-5678", "city": "Ho Chi Minh City", "jobTitle": "Agile Coach", "linkedinUrl": "https://linkedin.com/in/lethiphuong", "avatarUrl": "https://i.pravatar.cc/150?u=phuong", "companyIdx": 12},
    {"nameFirstName": "Pham", "nameLastName": "Quoc Viet", "emailsPrimaryEmail": "viet.pham@kms-technology.com", "phonePrimaryPhoneNumber": "+84-28-3636-1234", "city": "Ho Chi Minh City", "jobTitle": "Engineering Manager", "avatarUrl": "https://i.pravatar.cc/150?u=viet", "companyIdx": 13},
    {"nameFirstName": "Hoang", "nameLastName": "Van Duc", "emailsPrimaryEmail": "duc.hoang@saigontechnology.com", "phonePrimaryPhoneNumber": "+84-28-3521-4567", "city": "Ho Chi Minh City", "jobTitle": "Backend Lead", "avatarUrl": "https://i.pravatar.cc/150?u=duc", "companyIdx": 14},
    {"nameFirstName": "Vo", "nameLastName": "Thi Hanh", "emailsPrimaryEmail": "hanh.vo@fpt-software.com", "phonePrimaryPhoneNumber": "+84-24-7300-7301", "city": "Ha Noi", "jobTitle": "Business Development Manager", "linkedinUrl": "https://linkedin.com/in/vothihanh", "avatarUrl": "https://i.pravatar.cc/150?u=hanh", "companyIdx": 0},
    {"nameFirstName": "Do", "nameLastName": "Quang Minh", "emailsPrimaryEmail": "minh.do@techcombank.com.vn", "phonePrimaryPhoneNumber": "+84-24-3944-6790", "city": "Ha Noi", "jobTitle": "Risk Analyst", "avatarUrl": "https://i.pravatar.cc/150?u=qminh", "companyIdx": 7},
    {"nameFirstName": "Bui", "nameLastName": "Thi Kim Ngan", "emailsPrimaryEmail": "ngan.bui@vingroup.net", "phonePrimaryPhoneNumber": "+84-24-3974-9998", "city": "Ha Noi", "jobTitle": "AI Research Lead", "linkedinUrl": "https://linkedin.com/in/buithikimngan", "avatarUrl": "https://i.pravatar.cc/150?u=ngan", "companyIdx": 8},
    {"nameFirstName": "Dang", "nameLastName": "Hai Long", "emailsPrimaryEmail": "long.dang@vng.com.vn", "phonePrimaryPhoneNumber": "+84-28-3620-2001", "city": "Ho Chi Minh City", "jobTitle": "ML Platform Lead", "linkedinUrl": "https://linkedin.com/in/danghailong", "avatarUrl": "https://i.pravatar.cc/150?u=hlong", "companyIdx": 1},
    {"nameFirstName": "Ngo", "nameLastName": "Thi Thanh", "emailsPrimaryEmail": "thanh.ngo@momo.vn", "phonePrimaryPhoneNumber": "+84-28-7108-8889", "city": "Ho Chi Minh City", "jobTitle": "UX Research Lead", "avatarUrl": "https://i.pravatar.cc/150?u=thanh", "companyIdx": 3},
    {"nameFirstName": "Nguyen", "nameLastName": "Huu Phuc", "emailsPrimaryEmail": "phuc.nguyen@viettel.com.vn", "phonePrimaryPhoneNumber": "+84-24-6255-6790", "city": "Ha Noi", "jobTitle": "Cloud Architect", "linkedinUrl": "https://linkedin.com/in/nguyenhuuphuc", "avatarUrl": "https://i.pravatar.cc/150?u=phuc", "companyIdx": 2},
    {"nameFirstName": "Tran", "nameLastName": "Duc Thang", "emailsPrimaryEmail": "thang.tran@vnpay.vn", "phonePrimaryPhoneNumber": "+84-24-3775-8889", "city": "Ha Noi", "jobTitle": "Payment Systems Lead", "avatarUrl": "https://i.pravatar.cc/150?u=thang", "companyIdx": 5},
    {"nameFirstName": "Le", "nameLastName": "Minh Chau", "emailsPrimaryEmail": "chau.le@tiki.vn", "phonePrimaryPhoneNumber": "+84-28-7308-5201", "city": "Ho Chi Minh City", "jobTitle": "Data Science Manager", "linkedinUrl": "https://linkedin.com/in/leminhchau", "avatarUrl": "https://i.pravatar.cc/150?u=chau", "companyIdx": 4},
    {"nameFirstName": "Pham", "nameLastName": "Thi Yen", "emailsPrimaryEmail": "yen.pham@cmc.com.vn", "phonePrimaryPhoneNumber": "+84-24-3795-1235", "city": "Ha Noi", "jobTitle": "Project Manager", "avatarUrl": "https://i.pravatar.cc/150?u=yen", "companyIdx": 10},
    {"nameFirstName": "Hoang", "nameLastName": "Ba Tung", "emailsPrimaryEmail": "tung.hoang@kms-technology.com", "phonePrimaryPhoneNumber": "+84-28-3636-1235", "city": "Ho Chi Minh City", "jobTitle": "QA Lead", "avatarUrl": "https://i.pravatar.cc/150?u=tung", "companyIdx": 13},
]

OPPORTUNITIES_TEMPLATE = [
    {"name": "FPT AI Platform License", "stage": "WON", "amount": 5000000000, "closeDate": "2026-02-15T00:00:00Z", "probability": 100, "companyIdx": 0, "contactIdx": 0},
    {"name": "VNG Cloud Migration Suite", "stage": "NEGOTIATION", "amount": 3200000000, "closeDate": "2026-04-30T00:00:00Z", "probability": 75, "companyIdx": 1, "contactIdx": 1},
    {"name": "Viettel Smart City Analytics", "stage": "PROPOSAL", "amount": 4500000000, "closeDate": "2026-05-15T00:00:00Z", "probability": 50, "companyIdx": 2, "contactIdx": 2},
    {"name": "MoMo Payment Integration", "stage": "MEETING", "amount": 1200000000, "closeDate": "2026-06-01T00:00:00Z", "probability": 30, "companyIdx": 3, "contactIdx": 3},
    {"name": "Tiki Marketplace Automation", "stage": "INCOMING", "amount": 800000000, "closeDate": "2026-07-01T00:00:00Z", "probability": 15, "companyIdx": 4, "contactIdx": 4},
    {"name": "VNPay Compliance Module", "stage": "WON", "amount": 2800000000, "closeDate": "2026-01-20T00:00:00Z", "probability": 100, "companyIdx": 5, "contactIdx": 5},
    {"name": "Sendo E-commerce Dashboard", "stage": "LOST", "amount": 450000000, "closeDate": "2026-03-01T00:00:00Z", "probability": 0, "companyIdx": 6, "contactIdx": 6},
    {"name": "Techcombank Digital Banking Suite", "stage": "NEGOTIATION", "amount": 4800000000, "closeDate": "2026-05-30T00:00:00Z", "probability": 65, "companyIdx": 7, "contactIdx": 7},
    {"name": "Vingroup IoT Management", "stage": "PROPOSAL", "amount": 3500000000, "closeDate": "2026-06-15T00:00:00Z", "probability": 45, "companyIdx": 8, "contactIdx": 8},
    {"name": "VNPT IT Infrastructure Upgrade", "stage": "MEETING", "amount": 2200000000, "closeDate": "2026-07-15T00:00:00Z", "probability": 25, "companyIdx": 9, "contactIdx": 9},
    {"name": "CMC DevOps Platform", "stage": "INCOMING", "amount": 680000000, "closeDate": "2026-08-01T00:00:00Z", "probability": 10, "companyIdx": 10, "contactIdx": 10},
    {"name": "NashTech Agile Toolchain", "stage": "PROPOSAL", "amount": 920000000, "closeDate": "2026-05-01T00:00:00Z", "probability": 55, "companyIdx": 11, "contactIdx": 11},
    {"name": "KMS QA Automation Suite", "stage": "NEGOTIATION", "amount": 1500000000, "closeDate": "2026-04-15T00:00:00Z", "probability": 70, "companyIdx": 13, "contactIdx": 13},
    {"name": "Axon Active Project Tracker", "stage": "WON", "amount": 350000000, "closeDate": "2026-03-10T00:00:00Z", "probability": 100, "companyIdx": 12, "contactIdx": 12},
    {"name": "Saigon Tech Talent Portal", "stage": "MEETING", "amount": 280000000, "closeDate": "2026-08-30T00:00:00Z", "probability": 20, "companyIdx": 14, "contactIdx": 14},
    {"name": "FPT Enterprise Workflow v2", "stage": "PROPOSAL", "amount": 3800000000, "closeDate": "2026-06-30T00:00:00Z", "probability": 40, "companyIdx": 0, "contactIdx": 15},
    {"name": "Techcombank Fraud Detection AI", "stage": "INCOMING", "amount": 2500000000, "closeDate": "2026-09-01T00:00:00Z", "probability": 15, "companyIdx": 7, "contactIdx": 16},
    {"name": "Vingroup Smart Factory", "stage": "MEETING", "amount": 4200000000, "closeDate": "2026-08-15T00:00:00Z", "probability": 25, "companyIdx": 8, "contactIdx": 17},
    {"name": "VNG Gaming Analytics", "stage": "NEGOTIATION", "amount": 1800000000, "closeDate": "2026-05-20T00:00:00Z", "probability": 60, "companyIdx": 1, "contactIdx": 18},
    {"name": "MoMo Merchant Dashboard", "stage": "LOST", "amount": 600000000, "closeDate": "2026-02-28T00:00:00Z", "probability": 0, "companyIdx": 3, "contactIdx": 19},
]

QUOTES_TEMPLATE = [
    {"quoteNumber": "QT-2026-001", "status": "ACCEPTED", "subtotal": 5000000000, "taxRate": 10, "taxAmount": 500000000, "totalAmount": 5500000000, "validUntil": "2026-03-15T00:00:00Z", "terms": "NET_30", "notes": "FPT AI Platform License - 3 year agreement", "oppIdx": 0, "companyIdx": 0, "contactIdx": 0},
    {"quoteNumber": "QT-2026-002", "status": "SENT", "subtotal": 3200000000, "taxRate": 10, "taxAmount": 320000000, "totalAmount": 3520000000, "validUntil": "2026-05-30T00:00:00Z", "terms": "NET_45", "notes": "VNG Cloud Migration Suite - includes 12 months support", "oppIdx": 1, "companyIdx": 1, "contactIdx": 1},
    {"quoteNumber": "QT-2026-003", "status": "ACCEPTED", "subtotal": 2800000000, "taxRate": 10, "taxAmount": 280000000, "totalAmount": 3080000000, "validUntil": "2026-02-20T00:00:00Z", "terms": "NET_30", "notes": "VNPay Compliance Module - annual license", "oppIdx": 5, "companyIdx": 5, "contactIdx": 5},
    {"quoteNumber": "QT-2026-004", "status": "DRAFT", "subtotal": 4800000000, "taxRate": 10, "taxAmount": 480000000, "totalAmount": 5280000000, "validUntil": "2026-06-30T00:00:00Z", "terms": "NET_60", "notes": "Techcombank Digital Banking Suite - phased delivery", "oppIdx": 7, "companyIdx": 7, "contactIdx": 7},
    {"quoteNumber": "QT-2026-005", "status": "SENT", "subtotal": 4500000000, "taxRate": 10, "taxAmount": 450000000, "totalAmount": 4950000000, "validUntil": "2026-06-15T00:00:00Z", "terms": "NET_30", "notes": "Viettel Smart City Analytics - pilot + full deployment", "oppIdx": 2, "companyIdx": 2, "contactIdx": 2},
]

TASKS = [
    {"title": "Follow up with Nguyen Minh Tuan on FPT contract renewal", "body": "FPT enterprise license expires Q3. Schedule call to discuss renewal and upsell to Premium tier.", "status": "TODO", "dueDate": "2026-04-05T09:00:00Z", "priority": "HIGH"},
    {"title": "Prepare VNG demo environment", "body": "Set up sandbox with sample AI models and test data for Tran Thi Mai's team evaluation.", "status": "IN_PROGRESS", "dueDate": "2026-04-02T14:00:00Z", "priority": "HIGH"},
    {"title": "Send Viettel proposal v2", "body": "Le Hoang Nam requested updated pricing with volume discounts. Include migration timeline and SLA.", "status": "TODO", "dueDate": "2026-04-07T10:00:00Z", "priority": "MEDIUM"},
    {"title": "Review VNPay compliance requirements", "body": "Vo Thanh Son shared their PCIDSS and SBV checklist. Map features against requirements.", "status": "IN_PROGRESS", "dueDate": "2026-04-03T16:00:00Z", "priority": "HIGH"},
    {"title": "Update opportunity pipeline report for Q1", "body": "Monthly pipeline review next Monday. Pull latest numbers, prepare win/loss analysis deck.", "status": "TODO", "dueDate": "2026-04-06T11:00:00Z", "priority": "MEDIUM"},
    {"title": "Schedule Techcombank technical deep-dive", "body": "Bui Quang Huy wants 2-hour session on API architecture. Coordinate with engineering.", "status": "TODO", "dueDate": "2026-04-08T09:00:00Z", "priority": "MEDIUM"},
    {"title": "Close out Sendo opportunity", "body": "Do Thi Huong confirmed they chose a competitor. Document lessons learned, update CRM.", "status": "DONE", "dueDate": "2026-03-15T17:00:00Z", "priority": "LOW"},
    {"title": "Onboard Axon Active team", "body": "Le Thi Phuong signed the contract. Set up workspace, send welcome emails, schedule kickoff.", "status": "IN_PROGRESS", "dueDate": "2026-04-01T10:00:00Z", "priority": "HIGH"},
    {"title": "Draft Q1 revenue summary (VND)", "body": "Compile closed deals from Q1: FPT, VNPay, Axon Active. Calculate MRR in VND.", "status": "DONE", "dueDate": "2026-03-31T18:00:00Z", "priority": "MEDIUM"},
    {"title": "Research KMS Technology competitors", "body": "Pham Quoc Viet evaluating 3 other platforms. Research competitor pricing and feature gaps.", "status": "TODO", "dueDate": "2026-04-04T13:00:00Z", "priority": "MEDIUM"},
    {"title": "Fix webhook integration for Vingroup", "body": "Dang Minh Khoa reported webhook notifications delayed by 30+ min. Escalate to engineering.", "status": "IN_PROGRESS", "dueDate": "2026-04-02T09:00:00Z", "priority": "URGENT"},
    {"title": "Prepare Tet 2026 client appreciation gifts", "body": "Order Tet gift boxes for top 15 Vietnamese clients. Budget 3M VND per box.", "status": "DONE", "dueDate": "2026-01-20T09:00:00Z", "priority": "MEDIUM"},
    {"title": "Setup VNPT IT sandbox environment", "body": "Ngo Van Dat needs isolated test env with mock data. Prepare API docs and access credentials.", "status": "TODO", "dueDate": "2026-04-09T14:00:00Z", "priority": "MEDIUM"},
    {"title": "Renew Slack and Google Workspace licenses", "body": "Annual renewal due April 15. Get finance approval and process invoices.", "status": "TODO", "dueDate": "2026-04-12T10:00:00Z", "priority": "LOW"},
    {"title": "Plan Vietnam Tech Summit booth", "body": "VTS 2026 in HCMC on May 15-16. Book booth, design materials, plan demos.", "status": "TODO", "dueDate": "2026-04-20T09:00:00Z", "priority": "HIGH"},
]

NOTES = [
    {"title": "FPT Software — Key Decision Makers", "body": "Nguyen Minh Tuan (VP Eng) is the technical champion. Vo Thi Hanh (BD) handles procurement. Budget approved by their board in January. Prefer annual billing with NET-30.", "isPinned": True, "color": "BLUE"},
    {"title": "VNG Corporation — Competitive Intel", "body": "Tran Thi Mai evaluating Salesforce and Microsoft Dynamics. Our edge: Vietnamese language native support, local data hosting, lower per-seat cost. Key concern: integration with ZaloPay ecosystem.", "isPinned": False, "color": "YELLOW"},
    {"title": "Q1 2026 Win/Loss Analysis", "body": "Wins: FPT (existing relationship), VNPay (compliance features), Axon Active (fast deployment). Losses: Sendo (budget constraints), MoMo Merchant (competitor had existing integration). Pipeline trend: average deal size up 18% QoQ.", "isPinned": True, "color": "GREEN"},
    {"title": "Product Feedback — Vietnam Market", "body": "1. Vietnamese NLP for chatbot (4 accounts requested)\n2. VNPay/MoMo payment integration\n3. Multi-branch reporting (HCMC + HN)\n4. SBV compliance templates\n5. Vietnamese date/number formatting", "isPinned": False, "color": "PURPLE"},
    {"title": "Pricing Strategy — Vietnam 2026", "body": "Current tiers: Starter (2M VND/seat), Pro (5M VND/seat), Enterprise (custom). Considering Growth tier at 3.5M VND/seat for mid-market. Need to model impact on existing Pro customers.", "isPinned": False, "color": "BLUE"},
    {"title": "Techcombank — Technical Requirements", "body": "Bui Quang Huy needs: 99.99% uptime SLA, PCI-DSS compliance, real-time sync with T24 core banking, SBV audit trails, dedicated infrastructure in Vietnam DC.", "isPinned": True, "color": "RED"},
    {"title": "Meeting Notes — Vingroup Kickoff", "body": "Attendees: Dang Minh Khoa (Dir Tech), Bui Thi Kim Ngan (AI Lead), our team.\nDecided: Phase 1 deploys IoT dashboard by May 2026. Phase 2 adds AI predictive maintenance in Q3.\nAction: Send API docs to Khoa, weekly syncs on Tuesdays.", "isPinned": False, "color": "GREEN"},
    {"title": "NashTech Partnership Opportunity", "body": "Tran Van Binh proposed reseller partnership for Singapore and Malaysia markets. NashTech has 200+ enterprise clients across ASEAN. Could be significant channel revenue. Draft partner agreement.", "isPinned": True, "color": "YELLOW"},
    {"title": "Vietnam Tech Summit 2026 — Planning", "body": "May 15-16, SECC HCMC. Target: 500 booth visitors, 50 qualified leads. Budget: 200M VND. Need demo stations for AI Platform, Workflow Builder, Mobile App.", "isPinned": False, "color": "PURPLE"},
    {"title": "Viettel Smart City — Scope Notes", "body": "Le Hoang Nam wants: traffic monitoring, air quality analytics, citizen engagement portal. They have 5 pilot cities. Budget approved for 2026-2027. Technical POC needed by May.", "isPinned": True, "color": "BLUE"},
    {"title": "ASEAN Expansion Planning", "body": "Target markets: Singapore (via NashTech), Thailand (via FPT APAC), Indonesia (via Tiki network). Need: English/Thai/Bahasa localization, AWS Singapore region deployment, PDPA compliance.", "isPinned": False, "color": "GREEN"},
    {"title": "Tet 2026 Holiday Schedule Impact", "body": "Tet holiday Jan 25 - Feb 2. Most Vietnamese clients unavailable. FPT renewal deadline moved to Feb 15. All demos paused. Resume outreach Feb 3.", "isPinned": False, "color": "YELLOW"},
]

# ── Main ────────────────────────────────────────────────────────

def main():
    print("== BPMS Seed Data — Vietnam Market 2026 ==")
    print("   VietTech Solutions (HCMC + Hanoi)")
    print()
    print("Logging in...")
    token = login()
    print(f"   Token: {token[:20]}...")

    member_id = get_member_id(token)
    if member_id:
        print(f"   Member ID: {member_id[:8]}...")
    else:
        print("   No member found — audit fields will be empty")

    module_counts = {}

    # ══════════════════════════════════════════════════════════════
    # CRM Module (always present: company, person, opportunity, quote)
    # ══════════════════════════════════════════════════════════════

    # Companies
    print(f"\nCreating {len(COMPANIES)} companies...")
    company_ids = []
    for c in COMPANIES:
        cid = create(token, "company", c)
        company_ids.append(cid)
        if cid:
            print(f"   + {c['name']}")
        else:
            print(f"   x {c['name']} FAILED")

    # People
    print(f"\nCreating {len(PEOPLE_TEMPLATE)} people...")
    person_ids = []
    for p in PEOPLE_TEMPLATE:
        data = {k: v for k, v in p.items() if k != "companyIdx"}
        idx = p["companyIdx"]
        if idx < len(company_ids) and company_ids[idx]:
            data["companyId"] = company_ids[idx]
        pid = create(token, "person", data)
        person_ids.append(pid)
        if pid:
            print(f"   + {p['nameFirstName']} {p['nameLastName']}")
        else:
            print(f"   x {p['nameFirstName']} {p['nameLastName']} FAILED")

    # Opportunities
    print(f"\nCreating {len(OPPORTUNITIES_TEMPLATE)} opportunities...")
    opp_ids = []
    for o in OPPORTUNITIES_TEMPLATE:
        data = {k: v for k, v in o.items() if k not in ("companyIdx", "contactIdx")}
        cidx, pidx = o["companyIdx"], o["contactIdx"]
        if cidx < len(company_ids) and company_ids[cidx]:
            data["companyId"] = company_ids[cidx]
        if pidx < len(person_ids) and person_ids[pidx]:
            data["pointOfContactId"] = person_ids[pidx]
        oid = create(token, "opportunity", data)
        opp_ids.append(oid)
        if oid:
            print(f"   + {o['name']} ({o['stage']}, {o['amount']:,.0f} VND)")
        else:
            print(f"   x {o['name']} FAILED")

    # Quotes
    print(f"\nCreating {len(QUOTES_TEMPLATE)} quotes...")
    for q in QUOTES_TEMPLATE:
        data = {k: v for k, v in q.items() if k not in ("oppIdx", "companyIdx", "contactIdx")}
        if q["oppIdx"] < len(opp_ids) and opp_ids[q["oppIdx"]]:
            data["opportunityId"] = opp_ids[q["oppIdx"]]
        if q["companyIdx"] < len(company_ids) and company_ids[q["companyIdx"]]:
            data["companyId"] = company_ids[q["companyIdx"]]
        if q["contactIdx"] < len(person_ids) and person_ids[q["contactIdx"]]:
            data["contactId"] = person_ids[q["contactIdx"]]
        qid = create(token, "quote", data)
        if qid:
            print(f"   + {q['quoteNumber']} ({q['status']})")
        else:
            print(f"   x {q['quoteNumber']} FAILED")

    # ══════════════════════════════════════════════════════════════
    # Tasks Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "tasks"):
        print("\nSeeding Tasks module...")
        tasks_count = 0

        # Task Lists
        tl_data = [
            {"name": "Sprint 1 — AI Platform", "description": "Current sprint tasks for AI Platform v2", "color": "#4f46e5"},
            {"name": "Backlog", "description": "Prioritized backlog items", "color": "#6b7280"},
            {"name": "Done", "description": "Completed tasks", "color": "#22c55e", "isDefault": False},
        ]
        tl_ids = []
        for tl in tl_data:
            tid = create(token, "taskList", tl)
            tl_ids.append(tid)
            if tid:
                tasks_count += 1
                print(f"   + TaskList: {tl['name']}")

        # Tasks
        for i, t in enumerate(TASKS):
            data = dict(t)
            data["assigneeId"] = member_id
            if t["status"] == "DONE" and len(tl_ids) > 2 and tl_ids[2]:
                data["taskListId"] = tl_ids[2]
            elif t["status"] in ("IN_PROGRESS", "TODO") and tl_ids[0]:
                data["taskListId"] = tl_ids[0]
            clean = {k: v for k, v in data.items() if v is not None}
            tid = create(token, "task", clean)
            if tid:
                tasks_count += 1
                print(f"   + [{t['status']}] {t['title'][:50]}...")
            else:
                print(f"   x {t['title'][:50]} FAILED")

        # Task Comments
        tc_data = [
            {"body": "Called Nguyen Minh Tuan, he's interested in the premium tier. Scheduling demo next week.", "authorId": member_id},
            {"body": "VNG sandbox is ready. Sent credentials to Tran Thi Mai via email.", "authorId": member_id},
            {"body": "Updated the proposal with volume discounts as requested. Sending to Le Hoang Nam today.", "authorId": member_id},
            {"body": "VNPay compliance checklist has 42 items. We cover 38 natively, 4 need custom config.", "authorId": member_id},
            {"body": "Pipeline report shows 45B VND in active pipeline. Win rate at 35% for Q1.", "authorId": member_id},
            {"body": "Techcombank deep-dive scheduled for April 10, 2pm. Engineering team confirmed.", "authorId": member_id},
            {"body": "Lessons learned: Sendo needed Vietnamese payment gateway integration, we lacked it.", "authorId": member_id},
            {"body": "Axon Active onboarding complete. First workflow deployed successfully.", "authorId": member_id},
            {"body": "Q1 revenue: 8.15B VND. Above target by 12%.", "authorId": member_id},
            {"body": "Vietnam Tech Summit booth confirmed. Location B12, main hall.", "authorId": member_id},
        ]
        for tc in tc_data:
            clean = {k: v for k, v in tc.items() if v is not None}
            tcid = create(token, "taskComment", clean)
            if tcid:
                tasks_count += 1
                print(f"   + TaskComment: {tc['body'][:40]}...")

        module_counts["Tasks"] = tasks_count
        print(f"   Tasks complete! ({tasks_count} records)")
    else:
        print("\nTasks module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Notes Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "notes"):
        print("\nSeeding Notes module...")
        notes_count = 0

        note_ids = []
        for n in NOTES:
            data = dict(n)
            data["authorId"] = member_id
            clean = {k: v for k, v in data.items() if v is not None}
            nid = create(token, "note", clean)
            note_ids.append(nid)
            if nid:
                notes_count += 1
                print(f"   + {n['title'][:50]}...")
            else:
                print(f"   x {n['title'][:50]} FAILED")

        # Note Comments
        nc_data = [
            {"body": "Updated FPT contact info — Vo Thi Hanh is now primary BD contact.", "authorId": member_id, "noteIdx": 0},
            {"body": "VNG confirmed they need ZaloPay integration by Q3. Adding to roadmap.", "authorId": member_id, "noteIdx": 1},
            {"body": "Finance approved Tet gift budget. Ordering from Maison Marou.", "authorId": member_id, "noteIdx": 11},
            {"body": "NashTech partnership terms: 15% commission on referred deals, 2-year exclusivity for SG+MY.", "authorId": member_id, "noteIdx": 7},
            {"body": "Added Thai localization to ASEAN expansion timeline. Target Q4 2026.", "authorId": member_id, "noteIdx": 10},
            {"body": "Vingroup Phase 1 scope confirmed: 3 IoT dashboards, 50 sensor integrations.", "authorId": member_id, "noteIdx": 6},
        ]
        for nc in nc_data:
            idx = nc.pop("noteIdx")
            if idx < len(note_ids) and note_ids[idx]:
                nc["noteId"] = note_ids[idx]
            clean = {k: v for k, v in nc.items() if v is not None}
            ncid = create(token, "noteComment", clean)
            if ncid:
                notes_count += 1
                print(f"   + NoteComment: {nc['body'][:40]}...")

        module_counts["Notes"] = notes_count
        print(f"   Notes complete! ({notes_count} records)")
    else:
        print("\nNotes module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # HRM Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "hrm"):
        print("\nSeeding HRM module...")
        hrm_count = 0

        dept_data = [
            {"name": "Engineering", "description": "Software development, DevOps, and QA"},
            {"name": "Product", "description": "Product management and UX design"},
            {"name": "Sales", "description": "Sales and business development"},
            {"name": "Marketing", "description": "Marketing, content, and brand"},
            {"name": "Operations", "description": "HR, finance, and admin"},
        ]
        dept_ids = []
        for d in dept_data:
            did = create(token, "department", d)
            dept_ids.append(did)
            if did:
                hrm_count += 1
                print(f"   + Dept: {d['name']}")

        emp_data = [
            {"nameFirstName": "Nguyen", "nameLastName": "Van Thanh", "emailsPrimaryEmail": "thanh.nv@viettech.vn", "jobTitle": "Senior Full-stack Developer", "departmentId": 0, "salary": 45000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Tran", "nameLastName": "Thi Linh", "emailsPrimaryEmail": "linh.tt@viettech.vn", "jobTitle": "DevOps Engineer", "departmentId": 0, "salary": 42000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Le", "nameLastName": "Quoc Bao", "emailsPrimaryEmail": "bao.lq@viettech.vn", "jobTitle": "QA Lead", "departmentId": 0, "salary": 38000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Pham", "nameLastName": "Thi Thao", "emailsPrimaryEmail": "thao.pt@viettech.vn", "jobTitle": "Business Analyst", "departmentId": 1, "salary": 35000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Hoang", "nameLastName": "Duc Manh", "emailsPrimaryEmail": "manh.hd@viettech.vn", "jobTitle": "Product Manager", "departmentId": 1, "salary": 55000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Vo", "nameLastName": "Thi My", "emailsPrimaryEmail": "my.vt@viettech.vn", "jobTitle": "UI/UX Designer", "departmentId": 1, "salary": 32000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Do", "nameLastName": "Minh Hieu", "emailsPrimaryEmail": "hieu.dm@viettech.vn", "jobTitle": "Sales Manager", "departmentId": 2, "salary": 48000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Bui", "nameLastName": "Thi Nga", "emailsPrimaryEmail": "nga.bt@viettech.vn", "jobTitle": "Marketing Specialist", "departmentId": 3, "salary": 28000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Dang", "nameLastName": "Van Phong", "emailsPrimaryEmail": "phong.dv@viettech.vn", "jobTitle": "HR Manager", "departmentId": 4, "salary": 40000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Ngo", "nameLastName": "Thi Huyen", "emailsPrimaryEmail": "huyen.nt@viettech.vn", "jobTitle": "Accountant", "departmentId": 4, "salary": 25000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Nguyen", "nameLastName": "Hoang Long", "emailsPrimaryEmail": "long.nh@viettech.vn", "jobTitle": "Junior Developer", "departmentId": 0, "salary": 15000000, "status": "ACTIVE", "classification": "INTERNAL"},
            {"nameFirstName": "Tran", "nameLastName": "Minh Tri", "emailsPrimaryEmail": "tri.tm@viettech.vn", "jobTitle": "Intern", "departmentId": 0, "salary": 8000000, "status": "TERMINATED", "classification": "INTERNAL"},
        ]
        emp_ids = []
        for e in emp_data:
            data = {k: v for k, v in e.items() if k != "departmentId"}
            di = e["departmentId"]
            if di < len(dept_ids) and dept_ids[di]:
                data["departmentId"] = dept_ids[di]
            data["createdBy"] = member_id
            data["modifiedBy"] = member_id
            clean = {k: v for k, v in data.items() if v is not None}
            eid = create(token, "employee", clean)
            emp_ids.append(eid)
            if eid:
                hrm_count += 1
                print(f"   + Employee: {e['nameFirstName']} {e['nameLastName']}")

        # Leave Requests
        lr_data = [
            {"employeeId": emp_ids[0], "leaveType": "ANNUAL", "startDate": "2026-01-25T00:00:00Z", "endDate": "2026-02-02T00:00:00Z", "status": "APPROVED", "reason": "Tet Nguyen Dan holiday", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[1], "leaveType": "SICK", "startDate": "2026-03-20T00:00:00Z", "endDate": "2026-03-21T00:00:00Z", "status": "APPROVED", "reason": "Flu — visited clinic", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[3], "leaveType": "PERSONAL", "startDate": "2026-04-30T00:00:00Z", "endDate": "2026-05-01T00:00:00Z", "status": "PENDING", "reason": "Reunification Day bridge day", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[6], "leaveType": "ANNUAL", "startDate": "2026-06-01T00:00:00Z", "endDate": "2026-06-05T00:00:00Z", "status": "PENDING", "reason": "Family trip to Da Nang", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "leaveType": "PERSONAL", "startDate": "2026-05-15T00:00:00Z", "endDate": "2026-05-16T00:00:00Z", "status": "REJECTED", "reason": "Personal errand — conflict with product launch", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[8], "leaveType": "ANNUAL", "startDate": "2026-01-25T00:00:00Z", "endDate": "2026-02-03T00:00:00Z", "status": "APPROVED", "reason": "Extended Tet break — visiting family in Hue", "approverId": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for lr in lr_data:
            clean = {k: v for k, v in lr.items() if v is not None}
            lid = create(token, "leaveRequest", clean)
            if lid:
                hrm_count += 1
                print(f"   + Leave: {lr['leaveType']} ({lr['status']})")

        # Attendance
        att_data = [
            {"employeeId": emp_ids[0], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:00:00Z", "checkOut": "2026-03-31T17:30:00Z", "hoursWorked": 9.5, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[1], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T09:15:00Z", "checkOut": "2026-03-31T18:30:00Z", "hoursWorked": 9.25, "status": "LATE", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[2], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:30:00Z", "checkOut": "2026-03-31T17:30:00Z", "hoursWorked": 9, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[3], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:00:00Z", "checkOut": "2026-03-31T12:00:00Z", "hoursWorked": 4, "status": "HALF_DAY", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T07:45:00Z", "checkOut": "2026-03-31T18:00:00Z", "hoursWorked": 10.25, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[6], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:30:00Z", "checkOut": "2026-03-31T17:00:00Z", "hoursWorked": 8.5, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[7], "date": "2026-03-31T00:00:00Z", "status": "ABSENT", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[10], "date": "2026-03-31T00:00:00Z", "checkIn": "2026-03-31T08:00:00Z", "checkOut": "2026-03-31T17:00:00Z", "hoursWorked": 9, "status": "PRESENT", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for a in att_data:
            clean = {k: v for k, v in a.items() if v is not None}
            aid = create(token, "attendance", clean)
            if aid:
                hrm_count += 1
                print(f"   + Attendance: {a['status']}")

        # Payroll (VND monthly)
        pay_data = [
            {"employeeId": emp_ids[0], "period": "2026-03", "baseSalary": 45000000, "deductions": 4725000, "bonuses": 5000000, "netPay": 45275000, "status": "PAID", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "period": "2026-03", "baseSalary": 55000000, "deductions": 5775000, "bonuses": 8000000, "netPay": 57225000, "status": "PAID", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[6], "period": "2026-03", "baseSalary": 48000000, "deductions": 5040000, "bonuses": 12000000, "netPay": 54960000, "status": "PROCESSED", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[8], "period": "2026-03", "baseSalary": 40000000, "deductions": 4200000, "bonuses": 0, "netPay": 35800000, "status": "DRAFT", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[10], "period": "2026-03", "baseSalary": 15000000, "deductions": 1575000, "bonuses": 0, "netPay": 13425000, "status": "PAID", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for p in pay_data:
            clean = {k: v for k, v in p.items() if v is not None}
            pid = create(token, "payroll", clean)
            if pid:
                hrm_count += 1
                print(f"   + Payroll: {p['period']} ({p['status']})")

        # Performance Reviews
        pr_data = [
            {"employeeId": emp_ids[0], "reviewerId": member_id, "period": "2025-H2", "overallRating": 5, "goals": "Lead migration to Go microservices. Mentor 2 junior devs.", "achievements": "Completed API rewrite, 40% latency reduction. Mentored Nguyen Hoang Long.", "areasForImprovement": "Documentation could be more thorough.", "comments": "Excellent technical leadership.", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[4], "reviewerId": member_id, "period": "2025-H2", "overallRating": 4, "goals": "Launch AI Platform v2. Increase NPS by 10 points.", "achievements": "Launched on time. NPS increased 8 points (target was 10).", "areasForImprovement": "Better stakeholder communication during delays.", "comments": "Strong product vision, minor communication gaps.", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[6], "reviewerId": member_id, "period": "2025-H2", "overallRating": 5, "goals": "Close 10B VND in new business. Expand to 3 new enterprise accounts.", "achievements": "Closed 12.5B VND. Added FPT, VNPay, and Techcombank.", "areasForImprovement": "CRM data entry consistency.", "comments": "Top performer. Exceeded all targets.", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"employeeId": emp_ids[10], "reviewerId": member_id, "period": "Probation (90 days)", "overallRating": 3, "goals": "Complete onboarding. Deliver 3 feature tickets independently.", "achievements": "Completed 2 of 3 tickets. Good attitude, needs more mentoring.", "areasForImprovement": "Code review feedback incorporation. Testing practices.", "comments": "Promising but needs more guidance. Recommend extending probation by 1 month.", "status": "DRAFT", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for pr in pr_data:
            clean = {k: v for k, v in pr.items() if v is not None}
            prid = create(token, "performanceReview", clean)
            if prid:
                hrm_count += 1
                print(f"   + Review: {pr['period']} (rating {pr['overallRating']})")

        module_counts["HRM"] = hrm_count
        print(f"   HRM complete! ({hrm_count} records)")
    else:
        print("\nHRM module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Project Module (10 objects)
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "project"):
        print("\nSeeding Project module...")
        proj_count = 0

        proj_data = [
            {"name": "AI Platform v2", "description": "Next-gen AI platform with Vietnamese NLP, multi-model orchestration, and enterprise dashboards", "status": "EXECUTING", "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "actualCost": 2500000000, "plannedValue": 6000000000, "earnedValue": 2800000000, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Mobile Banking Integration", "description": "Integrate BPMS workflow engine with Techcombank T24 core banking for loan approval automation", "status": "PLANNING", "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-09-30T00:00:00Z", "actualCost": 0, "plannedValue": 4800000000, "earnedValue": 0, "companyId": company_ids[7] if len(company_ids) > 7 else None, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "E-commerce Marketplace", "description": "B2B marketplace platform for Vietnamese SMEs with VNPay integration and logistics tracking", "status": "MONITORING_CONTROLLING", "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-08-15T00:00:00Z", "actualCost": 1200000000, "plannedValue": 3500000000, "earnedValue": 1000000000, "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Smart City IoT", "description": "IoT dashboard and analytics for Viettel smart city pilot in 5 Vietnamese cities", "status": "PLANNING", "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-12-31T00:00:00Z", "actualCost": 0, "plannedValue": 8000000000, "earnedValue": 0, "companyId": company_ids[2] if len(company_ids) > 2 else None, "createdBy": member_id, "modifiedBy": member_id},
        ]
        proj_ids = []
        for pr in proj_data:
            clean = {k: v for k, v in pr.items() if v is not None}
            pid = create(token, "project", clean)
            proj_ids.append(pid)
            if pid:
                proj_count += 1
                print(f"   + Project: {pr['name']}")

        # Phases
        phase_data = [
            {"name": "Vietnamese NLP Research", "projectId": proj_ids[0], "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-02-28T00:00:00Z", "status": "CLOSING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Model Training & Fine-tuning", "projectId": proj_ids[0], "startDate": "2026-03-01T00:00:00Z", "endDate": "2026-04-15T00:00:00Z", "status": "EXECUTION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Platform Development", "projectId": proj_ids[0], "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-05-31T00:00:00Z", "status": "EXECUTION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Testing & Deployment", "projectId": proj_ids[0], "startDate": "2026-06-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Requirements & T24 API Study", "projectId": proj_ids[1], "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Marketplace Core Build", "projectId": proj_ids[2], "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "status": "EXECUTION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "VNPay Integration", "projectId": proj_ids[2], "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Sensor Network Design", "projectId": proj_ids[3], "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "status": "INITIATION", "createdBy": member_id, "modifiedBy": member_id},
        ]
        phase_ids = []
        for ph in phase_data:
            clean = {k: v for k, v in ph.items() if v is not None}
            phid = create(token, "phase", clean)
            phase_ids.append(phid)
            if phid:
                proj_count += 1
                print(f"   + Phase: {ph['name']}")

        # Milestones
        ms_data = [
            {"name": "Vietnamese NLP Model v1 Ready", "projectId": proj_ids[0], "dueDate": "2026-02-28T00:00:00Z", "status": "COMPLETED", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Model Accuracy 95%+ on Vietnamese Text", "projectId": proj_ids[0], "dueDate": "2026-04-15T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Beta Release to FPT", "projectId": proj_ids[0], "dueDate": "2026-05-15T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Production Go-Live", "projectId": proj_ids[0], "dueDate": "2026-06-30T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "T24 API Integration Complete", "projectId": proj_ids[1], "dueDate": "2026-06-30T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Marketplace MVP Launch", "projectId": proj_ids[2], "dueDate": "2026-04-30T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "VNPay Payment Live", "projectId": proj_ids[2], "dueDate": "2026-06-30T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Techcombank Pilot Approval", "projectId": proj_ids[1], "dueDate": "2026-04-15T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "IoT Sensor Network POC", "projectId": proj_ids[3], "dueDate": "2026-07-31T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Smart City Dashboard v1", "projectId": proj_ids[3], "dueDate": "2026-10-31T00:00:00Z", "status": "PENDING", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ms in ms_data:
            clean = {k: v for k, v in ms.items() if v is not None}
            mid = create(token, "milestone", clean)
            if mid:
                proj_count += 1
                print(f"   + Milestone: {ms['name']}")

        # Work Packages
        wp_data = [
            {"title": "Vietnamese tokenizer research", "projectId": proj_ids[0], "phaseId": phase_ids[0] if phase_ids[0] else None, "status": "CLOSED", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Training data collection (Vietnamese corpus)", "projectId": proj_ids[0], "phaseId": phase_ids[0] if phase_ids[0] else None, "status": "CLOSED", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Fine-tune LLM on Vietnamese business data", "projectId": proj_ids[0], "phaseId": phase_ids[1] if len(phase_ids) > 1 and phase_ids[1] else None, "status": "IN_PROGRESS", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Build model evaluation framework", "projectId": proj_ids[0], "phaseId": phase_ids[1] if len(phase_ids) > 1 and phase_ids[1] else None, "status": "IN_PROGRESS", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API gateway and model serving", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "IN_PROGRESS", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Dashboard UI (React)", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "OPEN", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Load testing (1000 concurrent users)", "projectId": proj_ids[0], "phaseId": phase_ids[3] if len(phase_ids) > 3 and phase_ids[3] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Security audit and pen testing", "projectId": proj_ids[0], "phaseId": phase_ids[3] if len(phase_ids) > 3 and phase_ids[3] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "T24 Core Banking API mapping", "projectId": proj_ids[1], "phaseId": phase_ids[4] if len(phase_ids) > 4 and phase_ids[4] else None, "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Loan approval workflow design", "projectId": proj_ids[1], "status": "OPEN", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Marketplace product catalog API", "projectId": proj_ids[2], "phaseId": phase_ids[5] if len(phase_ids) > 5 and phase_ids[5] else None, "status": "IN_PROGRESS", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Seller onboarding flow", "projectId": proj_ids[2], "phaseId": phase_ids[5] if len(phase_ids) > 5 and phase_ids[5] else None, "status": "IN_PROGRESS", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "VNPay payment gateway integration", "projectId": proj_ids[2], "phaseId": phase_ids[6] if len(phase_ids) > 6 and phase_ids[6] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Order management and logistics", "projectId": proj_ids[2], "phaseId": phase_ids[6] if len(phase_ids) > 6 and phase_ids[6] else None, "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "IoT sensor protocol evaluation", "projectId": proj_ids[3], "phaseId": phase_ids[7] if len(phase_ids) > 7 and phase_ids[7] else None, "status": "OPEN", "workPackageType": "ACTIVITY", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Air quality data pipeline", "projectId": proj_ids[3], "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Traffic monitoring dashboard", "projectId": proj_ids[3], "status": "OPEN", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Mobile app for field inspectors", "projectId": proj_ids[3], "status": "OPEN", "workPackageType": "DELIVERABLE", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Marketplace search engine (Elasticsearch)", "projectId": proj_ids[2], "phaseId": phase_ids[5] if len(phase_ids) > 5 and phase_ids[5] else None, "status": "OPEN", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "CI/CD pipeline for AI models", "projectId": proj_ids[0], "phaseId": phase_ids[2] if len(phase_ids) > 2 and phase_ids[2] else None, "status": "IN_PROGRESS", "workPackageType": "TASK", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        wp_ids = []
        for wp in wp_data:
            clean = {k: v for k, v in wp.items() if v is not None}
            wid = create(token, "workPackage", clean)
            wp_ids.append(wid)
            if wid:
                proj_count += 1
                print(f"   + WP: {wp['title']}")

        # Time Entries
        te_data = [
            {"workPackageId": wp_ids[0], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-01-20T00:00:00Z", "hours": 8, "description": "Vietnamese tokenizer literature review", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[0], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-01-21T00:00:00Z", "hours": 6, "description": "VnCoreNLP evaluation and benchmarking", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[1], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-02-05T00:00:00Z", "hours": 8, "description": "Scraping Vietnamese business corpus", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[2], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-03-10T00:00:00Z", "hours": 10, "description": "LLM fine-tuning experiment batch 1", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[2], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-03-15T00:00:00Z", "hours": 8, "description": "Hyperparameter optimization", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[4], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-01T00:00:00Z", "hours": 8, "description": "API gateway setup with rate limiting", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[4], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-02T00:00:00Z", "hours": 7, "description": "Model serving infrastructure (GPU)", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[10], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-01T00:00:00Z", "hours": 8, "description": "Product catalog schema design", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[10], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-02T00:00:00Z", "hours": 6, "description": "REST API implementation", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[11], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-15T00:00:00Z", "hours": 8, "description": "Seller registration flow UI", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[11], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-16T00:00:00Z", "hours": 5, "description": "KYC document upload integration", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[19], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-04-03T00:00:00Z", "hours": 8, "description": "GitHub Actions pipeline for model deployment", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[3], "projectId": proj_ids[0], "memberId": member_id, "date": "2026-03-20T00:00:00Z", "hours": 6, "description": "Evaluation metrics framework (BLEU, ROUGE)", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[18], "projectId": proj_ids[2], "memberId": member_id, "date": "2026-03-25T00:00:00Z", "hours": 8, "description": "Elasticsearch index design for products", "createdBy": member_id, "modifiedBy": member_id},
            {"workPackageId": wp_ids[8], "projectId": proj_ids[1], "memberId": member_id, "date": "2026-04-05T00:00:00Z", "hours": 4, "description": "T24 REST API documentation review", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for te in te_data:
            clean = {k: v for k, v in te.items() if v is not None}
            teid = create(token, "timeEntry", clean)
            if teid:
                proj_count += 1
                print(f"   + TimeEntry: {te['description']}")

        # Risks
        risk_data = [
            {"title": "Vietnamese NLP data quality", "projectId": proj_ids[0], "probability": "HIGH", "impact": "HIGH", "status": "RESPONDING", "riskResponse": "MITIGATE", "description": "Limited high-quality Vietnamese business text corpus. May affect model accuracy.", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "GPU shortage for training", "projectId": proj_ids[0], "probability": "MEDIUM", "impact": "HIGH", "status": "IDENTIFIED", "riskResponse": "MITIGATE", "description": "Cloud GPU instances (A100) frequently unavailable in Asia Pacific region.", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "T24 API compatibility", "projectId": proj_ids[1], "probability": "HIGH", "impact": "MEDIUM", "status": "ANALYZING", "riskResponse": "AVOID", "description": "Techcombank T24 uses legacy SOAP API. May need adapter layer.", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "VNPay certification delays", "projectId": proj_ids[2], "probability": "MEDIUM", "impact": "HIGH", "status": "IDENTIFIED", "riskResponse": "TRANSFER", "description": "VNPay merchant certification takes 4-6 weeks. Could delay marketplace launch.", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Smart City regulatory approval", "projectId": proj_ids[3], "probability": "MEDIUM", "impact": "HIGH", "status": "MONITORING", "riskResponse": "ACCEPT", "description": "Vietnam Ministry of IT requires approval for city-wide IoT sensor deployment.", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Key developer turnover (Tet effect)", "projectId": proj_ids[0], "probability": "MEDIUM", "impact": "HIGH", "status": "RESPONDING", "riskResponse": "MITIGATE", "description": "Post-Tet job market surge. 2 senior devs received competing offers.", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for r in risk_data:
            clean = {k: v for k, v in r.items() if v is not None}
            rid = create(token, "risk", clean)
            if rid:
                proj_count += 1
                print(f"   + Risk: {r['title']}")

        # Stakeholders
        sh_data = [
            {"projectId": proj_ids[0], "name": "Nguyen Minh Tuan (FPT)", "contactPersonId": person_ids[0] if person_ids else None, "role": "Key Client Sponsor", "influence": "HIGH", "engagement": "LEADING", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "name": "Bui Quang Huy (Techcombank)", "contactPersonId": person_ids[7] if len(person_ids) > 7 else None, "role": "Project Sponsor", "influence": "HIGH", "engagement": "LEADING", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "name": "Vo Thanh Son (VNPay)", "contactPersonId": person_ids[5] if len(person_ids) > 5 else None, "role": "Payment Partner", "influence": "MEDIUM", "engagement": "SUPPORTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[3], "name": "Le Hoang Nam (Viettel)", "contactPersonId": person_ids[2] if len(person_ids) > 2 else None, "role": "Client Sponsor", "influence": "HIGH", "engagement": "LEADING", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "name": "Bui Thi Kim Ngan (Vingroup)", "contactPersonId": person_ids[17] if len(person_ids) > 17 else None, "role": "AI Advisor", "influence": "MEDIUM", "engagement": "SUPPORTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for sh in sh_data:
            clean = {k: v for k, v in sh.items() if v is not None}
            sid = create(token, "stakeholder", clean)
            if sid:
                proj_count += 1
                print(f"   + Stakeholder: {sh['name']}")

        # Change Requests
        cr_data = [
            {"projectId": proj_ids[0], "title": "Add Vietnamese voice-to-text support", "description": "FPT requests speech recognition for Vietnamese call center use case", "status": "APPROVED", "priority": "MEDIUM", "impact": "MEDIUM", "category": "SCOPE", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "title": "Multi-GPU inference support", "description": "Scale model serving across multiple GPUs for enterprise throughput", "status": "SUBMITTED", "priority": "HIGH", "impact": "HIGH", "category": "COST", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "title": "Add SBV compliance reporting", "description": "State Bank of Vietnam requires monthly transaction audit reports", "status": "UNDER_REVIEW", "priority": "HIGH", "impact": "HIGH", "category": "SCOPE", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "title": "MoMo payment gateway addition", "description": "Sellers request MoMo as alternative to VNPay", "status": "SUBMITTED", "priority": "MEDIUM", "impact": "MEDIUM", "category": "SCOPE", "requestedById": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for cr in cr_data:
            clean = {k: v for k, v in cr.items() if v is not None}
            crid = create(token, "changeRequest", clean)
            if crid:
                proj_count += 1
                print(f"   + ChangeRequest: {cr['title']}")

        # Resource Allocations
        ra_data = [
            {"projectId": proj_ids[0], "memberId": member_id, "role": "AI/ML Engineer", "allocationPercent": 100, "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[0], "memberId": member_id, "role": "Full-stack Developer", "allocationPercent": 80, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[1], "memberId": member_id, "role": "Integration Architect", "allocationPercent": 50, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-09-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "memberId": member_id, "role": "Backend Developer", "allocationPercent": 100, "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-08-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[3], "memberId": member_id, "role": "IoT Engineer", "allocationPercent": 100, "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-12-31T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"projectId": proj_ids[2], "memberId": member_id, "role": "QA Engineer", "allocationPercent": 50, "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-08-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ra in ra_data:
            clean = {k: v for k, v in ra.items() if v is not None}
            raid = create(token, "resourceAllocation", clean)
            if raid:
                proj_count += 1
                print(f"   + Resource: {ra['role']}")

        # Issues
        issue_data = [
            {"title": "Vietnamese diacritical marks stripped in search", "projectId": proj_ids[0], "status": "OPEN", "priority": "CRITICAL", "description": "Search index strips Vietnamese diacritics, causing incorrect results for words like 'bao' vs 'bao' (newspaper vs report).", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Model inference timeout on long documents", "projectId": proj_ids[0], "status": "IN_PROGRESS", "priority": "HIGH", "description": "Documents > 5000 words cause inference timeout. Need chunking strategy.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "T24 SOAP adapter memory leak", "projectId": proj_ids[1], "status": "OPEN", "priority": "HIGH", "description": "SOAP XML parser leaks memory under sustained load. Affects loan processing.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "VNPay callback URL mismatch in staging", "projectId": proj_ids[2], "status": "OPEN", "priority": "MEDIUM", "description": "VNPay IPN callback returns 404 on staging env. Prod URL works fine.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Marketplace image upload slow on 3G", "projectId": proj_ids[2], "status": "IN_PROGRESS", "priority": "MEDIUM", "description": "Vietnamese rural sellers on 3G networks experience 30s+ upload times. Need compression.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "IoT sensor data format inconsistency", "projectId": proj_ids[3], "status": "OPEN", "priority": "HIGH", "description": "Different sensor manufacturers use different JSON schemas. Need normalization layer.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Dashboard chart rendering error on Safari", "projectId": proj_ids[0], "status": "OPEN", "priority": "LOW", "description": "D3.js charts fail to render on Safari 17. Works on Chrome and Firefox.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Seller KYC verification queue backlog", "projectId": proj_ids[2], "status": "IN_PROGRESS", "priority": "HIGH", "description": "Manual KYC review queue at 200+ pending. Need automated verification.", "assigneeId": member_id, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for iss in issue_data:
            clean = {k: v for k, v in iss.items() if v is not None}
            iid = create(token, "issue", clean)
            if iid:
                proj_count += 1
                print(f"   + Issue: {iss['title'][:50]}")

        module_counts["Project"] = proj_count
        print(f"   Project complete! ({proj_count} records)")
    else:
        print("\nProject module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Finance Module (VND)
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "finance"):
        print("\nSeeding Finance module...")
        fin_count = 0

        acct_data = [
            {"name": "Tai Khoan Giao Dich (Operating)", "accountType": "ASSET", "balance": 12000000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Cong No Phai Thu (Receivable)", "accountType": "ASSET", "balance": 8500000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Cong No Phai Tra (Payable)", "accountType": "LIABILITY", "balance": 3200000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Doanh Thu (Revenue)", "accountType": "REVENUE", "balance": 25000000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Tien Mat (Cash)", "accountType": "ASSET", "balance": 500000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Thue GTGT (VAT Tax)", "accountType": "LIABILITY", "balance": 1800000000, "currency": "VND", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        acct_ids = []
        for a in acct_data:
            clean = {k: v for k, v in a.items() if v is not None}
            aid = create(token, "account", clean)
            acct_ids.append(aid)
            if aid:
                fin_count += 1
                print(f"   + Account: {a['name']}")

        inv_data = [
            {"invoiceNumber": "INV-2026-001", "companyId": company_ids[0] if company_ids else None, "amount": 5000000000, "tax": 500000000, "total": 5500000000, "status": "PAID", "issuedDate": "2026-02-15T00:00:00Z", "dueDate": "2026-03-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-002", "companyId": company_ids[5] if len(company_ids) > 5 else None, "amount": 2800000000, "tax": 280000000, "total": 3080000000, "status": "PAID", "issuedDate": "2026-01-20T00:00:00Z", "dueDate": "2026-02-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-003", "companyId": company_ids[12] if len(company_ids) > 12 else None, "amount": 350000000, "tax": 35000000, "total": 385000000, "status": "PAID", "issuedDate": "2026-03-10T00:00:00Z", "dueDate": "2026-04-10T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-004", "companyId": company_ids[1] if len(company_ids) > 1 else None, "amount": 1600000000, "tax": 160000000, "total": 1760000000, "status": "SENT", "issuedDate": "2026-03-25T00:00:00Z", "dueDate": "2026-04-25T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-005", "companyId": company_ids[2] if len(company_ids) > 2 else None, "amount": 2250000000, "tax": 225000000, "total": 2475000000, "status": "DRAFT", "issuedDate": "2026-03-30T00:00:00Z", "dueDate": "2026-04-30T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-006", "companyId": company_ids[7] if len(company_ids) > 7 else None, "amount": 2400000000, "tax": 240000000, "total": 2640000000, "status": "SENT", "issuedDate": "2026-04-01T00:00:00Z", "dueDate": "2026-05-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-007", "companyId": company_ids[8] if len(company_ids) > 8 else None, "amount": 1750000000, "tax": 175000000, "total": 1925000000, "status": "DRAFT", "issuedDate": "2026-04-02T00:00:00Z", "dueDate": "2026-05-02T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-008", "companyId": company_ids[13] if len(company_ids) > 13 else None, "amount": 750000000, "tax": 75000000, "total": 825000000, "status": "OVERDUE", "issuedDate": "2026-02-01T00:00:00Z", "dueDate": "2026-03-01T00:00:00Z", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-009", "companyId": company_ids[9] if len(company_ids) > 9 else None, "amount": 1100000000, "tax": 110000000, "total": 1210000000, "status": "SENT", "issuedDate": "2026-03-15T00:00:00Z", "dueDate": "2026-04-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceNumber": "INV-2026-010", "companyId": company_ids[11] if len(company_ids) > 11 else None, "amount": 460000000, "tax": 46000000, "total": 506000000, "status": "PAID", "issuedDate": "2026-03-01T00:00:00Z", "dueDate": "2026-04-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        inv_ids = []
        for inv in inv_data:
            clean = {k: v for k, v in inv.items() if v is not None}
            iid = create(token, "invoice", clean)
            inv_ids.append(iid)
            if iid:
                fin_count += 1
                print(f"   + Invoice: {inv['invoiceNumber']} ({inv['status']})")

        pmt_data = [
            {"invoiceId": inv_ids[0], "amount": 5500000000, "date": "2026-03-10T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "VCB-20260310-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[1], "amount": 1540000000, "date": "2026-02-10T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "TCB-20260210-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[1], "amount": 1540000000, "date": "2026-02-18T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "TCB-20260218-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[2], "amount": 385000000, "date": "2026-03-28T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "VCB-20260328-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[9], "amount": 506000000, "date": "2026-03-25T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "VCB-20260325-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[3], "amount": 880000000, "date": "2026-04-01T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "VCB-20260401-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[7], "amount": 412500000, "date": "2026-03-15T00:00:00Z", "method": "BANK_TRANSFER", "referenceNumber": "VIB-20260315-001", "createdBy": member_id, "modifiedBy": member_id},
            {"invoiceId": inv_ids[7], "amount": 412500000, "method": "BANK_TRANSFER", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for pm in pmt_data:
            clean = {k: v for k, v in pm.items() if v is not None}
            pmid = create(token, "payment", clean)
            if pmid:
                fin_count += 1
                print(f"   + Payment: {pm['amount']:,.0f} VND")

        exp_data = [
            {"title": "Van phong HCMC — tien thue Q1", "amount": 180000000, "category": "OFFICE", "date": "2026-03-31T00:00:00Z", "status": "APPROVED", "description": "Office rent — Nguyen Hue, Q.1, HCMC (3 months)", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Coworking Hanoi — Up Coworking Space", "amount": 45000000, "category": "OFFICE", "date": "2026-03-31T00:00:00Z", "status": "APPROVED", "description": "Hanoi branch coworking — 10 hot desks", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "AWS Cloud Hosting Q1", "amount": 350000000, "category": "EQUIPMENT", "date": "2026-03-31T00:00:00Z", "status": "APPROVED", "description": "AWS Asia Pacific (Singapore) — EC2, RDS, S3", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Google Workspace annual", "amount": 85000000, "category": "SOFTWARE", "date": "2026-01-15T00:00:00Z", "status": "APPROVED", "description": "50 seats Google Workspace Business Plus", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Cong tac Da Nang — khach hang Viettel", "amount": 15000000, "category": "TRAVEL", "date": "2026-03-10T00:00:00Z", "status": "APPROVED", "description": "Flight + hotel Da Nang — Viettel smart city meeting", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Tiep khach Techcombank", "amount": 8500000, "category": "OTHER", "date": "2026-02-20T00:00:00Z", "status": "APPROVED", "description": "Dinner at Noir Dining — Bui Quang Huy + team", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "GPU Cloud (Lambda Labs) — AI training", "amount": 250000000, "category": "EQUIPMENT", "date": "2026-03-01T00:00:00Z", "status": "APPROVED", "description": "8x A100 instances for Vietnamese NLP training", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Figma Enterprise annual", "amount": 42000000, "category": "SOFTWARE", "date": "2026-01-01T00:00:00Z", "status": "APPROVED", "description": "12 seats Figma Enterprise — design team", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Vietnam Tech Summit booth", "amount": 120000000, "category": "OTHER", "date": "2026-03-25T00:00:00Z", "status": "PENDING", "description": "Booth B12 + banner + demo stations for VTS May 2026", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Tet 2026 gift boxes", "amount": 45000000, "category": "OTHER", "date": "2026-01-20T00:00:00Z", "status": "APPROVED", "description": "Maison Marou gift boxes x15 for top clients", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Security audit — CyStack", "amount": 150000000, "category": "OTHER", "date": "2026-02-01T00:00:00Z", "status": "APPROVED", "description": "Annual penetration testing by CyStack (Vietnamese security firm)", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Legal review — NashTech partnership", "amount": 35000000, "category": "OTHER", "date": "2026-03-25T00:00:00Z", "status": "PENDING", "description": "Rajah & Tann — partnership agreement review for ASEAN expansion", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ex in exp_data:
            clean = {k: v for k, v in ex.items() if v is not None}
            eid = create(token, "expense", clean)
            if eid:
                fin_count += 1
                print(f"   + Expense: {ex['title'][:40]}")

        budget_data = [
            {"name": "Q2 2026 Operating Budget", "totalAmount": 3500000000, "spentAmount": 0, "remainingAmount": 3500000000, "fiscalYear": "2026-Q2", "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "AI R&D Budget 2026", "totalAmount": 5000000000, "spentAmount": 1800000000, "remainingAmount": 3200000000, "fiscalYear": "2026", "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Marketing Budget H1 2026", "totalAmount": 800000000, "spentAmount": 450000000, "remainingAmount": 350000000, "fiscalYear": "2026-H1", "status": "ACTIVE", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for b in budget_data:
            clean = {k: v for k, v in b.items() if v is not None}
            bid = create(token, "budget", clean)
            if bid:
                fin_count += 1
                print(f"   + Budget: {b['name']}")

        # Journal Entries
        je_data = [
            {"description": "Revenue recognition — FPT AI Platform", "status": "POSTED", "totalDebit": 5500000000, "totalCredit": 5500000000, "createdBy": member_id, "modifiedBy": member_id},
            {"description": "Revenue recognition — VNPay Compliance", "status": "POSTED", "totalDebit": 3080000000, "totalCredit": 3080000000, "createdBy": member_id, "modifiedBy": member_id},
            {"description": "AWS hosting expense Q1", "status": "POSTED", "totalDebit": 350000000, "totalCredit": 350000000, "createdBy": member_id, "modifiedBy": member_id},
            {"description": "Payroll March 2026", "status": "POSTED", "totalDebit": 420000000, "totalCredit": 420000000, "createdBy": member_id, "modifiedBy": member_id},
            {"description": "VAT payment Q1", "status": "DRAFT", "totalDebit": 1200000000, "totalCredit": 1200000000, "createdBy": member_id, "modifiedBy": member_id},
            {"description": "Office rent HCMC Q1", "status": "POSTED", "totalDebit": 180000000, "totalCredit": 180000000, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for je in je_data:
            clean = {k: v for k, v in je.items() if v is not None}
            jeid = create(token, "journalEntry", clean)
            if jeid:
                fin_count += 1
                print(f"   + JournalEntry: {je['description'][:40]}")

        module_counts["Finance"] = fin_count
        print(f"   Finance complete! ({fin_count} records)")
    else:
        print("\nFinance module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Inventory Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "inventory"):
        print("\nSeeding Inventory module...")
        inv_count = 0

        sup_data = [
            {"name": "Phong Vu Computer", "contactEmail": "b2b@phongvu.vn", "contactPhone": "+84-28-3997-8888", "address": "123 Nguyen Thi Minh Khai, Q.1, HCMC", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "The Gioi Di Dong (MWG)", "contactEmail": "corporate@thegioididong.com", "contactPhone": "+84-28-3622-1234", "address": "128 Tran Quang Khai, Q.1, HCMC", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "FPT Shop", "contactEmail": "b2b@fptshop.com.vn", "contactPhone": "+84-28-7303-6789", "address": "261-263 Khanh Hoi, Q.4, HCMC", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Nguyen Kim", "contactEmail": "corporate@nguyenkim.com", "contactPhone": "+84-28-3832-5678", "address": "63 Tran Hung Dao, Q.1, HCMC", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "CellphoneS", "contactEmail": "b2b@cellphones.com.vn", "contactPhone": "+84-28-7108-9999", "address": "391 Tran Hung Dao, Q.1, HCMC", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        sup_ids = []
        for s in sup_data:
            clean = {k: v for k, v in s.items() if v is not None}
            sid = create(token, "supplier", clean)
            sup_ids.append(sid)
            if sid:
                inv_count += 1
                print(f"   + Supplier: {s['name']}")

        wh_data = [
            {"name": "Kho HCMC — Quan 7", "address": "456 Nguyen Van Linh, Q.7, HCMC", "capacity": 5000, "status": "ACTIVE"},
            {"name": "Kho Hanoi — Cau Giay", "address": "78 Duy Tan, Cau Giay, Ha Noi", "capacity": 3000, "status": "ACTIVE"},
            {"name": "Kho Da Nang — Hai Chau", "address": "234 Nguyen Van Linh, Hai Chau, Da Nang", "capacity": 2000, "status": "ACTIVE"},
        ]
        wh_ids = []
        for w in wh_data:
            wid = create(token, "warehouse", w)
            wh_ids.append(wid)
            if wid:
                inv_count += 1
                print(f"   + Warehouse: {w['name']}")

        prod_data = [
            {"name": "MacBook Pro 16\" M4 Pro", "sku": "LAP-MBP16-001", "category": "HARDWARE", "unitPrice": 65000000, "currentStock": 25, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Dell UltraSharp 27\" 4K Monitor", "sku": "MON-DU27-002", "category": "HARDWARE", "unitPrice": 12000000, "currentStock": 40, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Dell PowerEdge R760 Server", "sku": "SRV-R760-003", "category": "HARDWARE", "unitPrice": 180000000, "currentStock": 8, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Cisco Catalyst 9300 Switch", "sku": "NET-C9300-004", "category": "HARDWARE", "unitPrice": 45000000, "currentStock": 15, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Logitech MX Master 3S Mouse", "sku": "PER-MXM3-005", "category": "ACCESSORIES", "unitPrice": 2500000, "currentStock": 60, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Samsung 990 Pro 2TB NVMe SSD", "sku": "STR-SSD2T-006", "category": "STORAGE", "unitPrice": 5500000, "currentStock": 100, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "APC Smart-UPS 1500VA", "sku": "PWR-UPS15-007", "category": "HARDWARE", "unitPrice": 8500000, "currentStock": 20, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Keychron K8 Pro Keyboard", "sku": "PER-K8P-008", "category": "ACCESSORIES", "unitPrice": 2800000, "currentStock": 35, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "TP-Link Omada AP", "sku": "NET-TLAP-009", "category": "HARDWARE", "unitPrice": 3200000, "currentStock": 30, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Lenovo ThinkPad X1 Carbon Gen 12", "sku": "LAP-X1C12-010", "category": "HARDWARE", "unitPrice": 42000000, "currentStock": 0, "status": "DISCONTINUED", "createdBy": member_id, "modifiedBy": member_id},
        ]
        prod_ids = []
        for pr in prod_data:
            clean = {k: v for k, v in pr.items() if v is not None}
            pid = create(token, "product", clean)
            prod_ids.append(pid)
            if pid:
                inv_count += 1
                print(f"   + Product: {pr['name'][:40]}")

        sm_data = [
            {"productId": prod_ids[0], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 20, "date": "2026-01-15T00:00:00Z", "reference": "PO-2026-001", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[0], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -5, "date": "2026-02-10T00:00:00Z", "reference": "EMP-ISSUE-012", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[0], "warehouseId": wh_ids[1], "movementType": "IN", "quantity": 10, "date": "2026-01-20T00:00:00Z", "reference": "PO-2026-002", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[1], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 30, "date": "2026-02-01T00:00:00Z", "reference": "PO-2026-003", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[1], "warehouseId": wh_ids[1], "movementType": "IN", "quantity": 10, "date": "2026-02-01T00:00:00Z", "reference": "PO-2026-003", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[2], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 5, "date": "2026-03-01T00:00:00Z", "reference": "PO-2026-004", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[2], "warehouseId": wh_ids[2], "movementType": "IN", "quantity": 3, "date": "2026-03-05T00:00:00Z", "reference": "PO-2026-005", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[3], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 10, "date": "2026-01-10T00:00:00Z", "reference": "PO-2026-006", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[3], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -2, "date": "2026-03-15T00:00:00Z", "reference": "PROJ-SC-IOT", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[4], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 50, "date": "2026-01-05T00:00:00Z", "reference": "PO-2026-007", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[5], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 80, "date": "2026-02-15T00:00:00Z", "reference": "PO-2026-008", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[5], "warehouseId": wh_ids[1], "movementType": "TRANSFER", "quantity": 20, "date": "2026-03-01T00:00:00Z", "reference": "TR-2026-001", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[6], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 15, "date": "2026-02-20T00:00:00Z", "reference": "PO-2026-009", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[7], "warehouseId": wh_ids[0], "movementType": "IN", "quantity": 30, "date": "2026-01-25T00:00:00Z", "reference": "PO-2026-010", "createdBy": member_id, "modifiedBy": member_id},
            {"productId": prod_ids[9], "warehouseId": wh_ids[0], "movementType": "OUT", "quantity": -8, "date": "2026-03-20T00:00:00Z", "reference": "CLEARANCE-001", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for sm in sm_data:
            clean = {k: v for k, v in sm.items() if v is not None}
            smid = create(token, "stockMovement", clean)
            if smid:
                inv_count += 1
                print(f"   + Stock: {sm['movementType']} {sm['quantity']} ({sm['reference']})")

        po_data = [
            {"orderNumber": "PO-2026-011", "supplierId": sup_ids[0] if sup_ids[0] else None, "total": 1300000000, "status": "RECEIVED", "orderDate": "2026-01-10T00:00:00Z", "expectedDate": "2026-01-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-012", "supplierId": sup_ids[2] if len(sup_ids) > 2 and sup_ids[2] else None, "total": 650000000, "status": "CONFIRMED", "orderDate": "2026-03-20T00:00:00Z", "expectedDate": "2026-04-05T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-013", "supplierId": sup_ids[1] if len(sup_ids) > 1 and sup_ids[1] else None, "total": 480000000, "status": "SUBMITTED", "orderDate": "2026-03-28T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-014", "supplierId": sup_ids[3] if len(sup_ids) > 3 and sup_ids[3] else None, "total": 360000000, "status": "RECEIVED", "orderDate": "2026-02-15T00:00:00Z", "expectedDate": "2026-02-20T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-015", "supplierId": sup_ids[4] if len(sup_ids) > 4 and sup_ids[4] else None, "total": 84000000, "status": "CONFIRMED", "orderDate": "2026-03-30T00:00:00Z", "expectedDate": "2026-04-10T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"orderNumber": "PO-2026-016", "supplierId": sup_ids[0] if sup_ids[0] else None, "total": 900000000, "status": "SUBMITTED", "orderDate": "2026-04-01T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for po in po_data:
            clean = {k: v for k, v in po.items() if v is not None}
            poid = create(token, "purchaseOrder", clean)
            if poid:
                inv_count += 1
                print(f"   + PO: {po['orderNumber']} ({po['status']})")

        module_counts["Inventory"] = inv_count
        print(f"   Inventory complete! ({inv_count} records)")
    else:
        print("\nInventory module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Document Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "document"):
        print("\nSeeding Document module...")
        doc_count = 0

        folder_data = [
            {"name": "HR Policies", "description": "Company HR policies and employee handbook"},
            {"name": "Contracts", "description": "Client and vendor contracts"},
            {"name": "Technical Docs", "description": "Architecture documents and API specs"},
            {"name": "Finance", "description": "Financial reports and tax documents"},
        ]
        folder_ids = []
        for f in folder_data:
            fid = create(token, "folder", f)
            folder_ids.append(fid)
            if fid:
                doc_count += 1
                print(f"   + Folder: {f['name']}")

        doc_data = [
            {"title": "FPT Software — Hop Dong Dich Vu (MSA)", "documentNumber": "DOC-2026-001", "revisionNumber": 2, "version": 2, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "PUBLISHED", "classification": "CONFIDENTIAL", "companyId": company_ids[0] if company_ids else None, "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "VNPay — Thoa Thuan Bao Mat (NDA)", "documentNumber": "DOC-2026-002", "revisionNumber": 1, "version": 1, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "PUBLISHED", "classification": "CONFIDENTIAL", "companyId": company_ids[5] if len(company_ids) > 5 else None, "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "AI Platform v2 — Architecture Document", "documentNumber": "DOC-2026-003", "revisionNumber": 3, "version": 3, "folderId": folder_ids[2] if len(folder_ids) > 2 and folder_ids[2] else None, "status": "PUBLISHED", "classification": "INTERNAL", "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Techcombank — De Xuat Hop Tac (Proposal)", "documentNumber": "DOC-2026-004", "revisionNumber": 2, "version": 2, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "DRAFT", "classification": "CONFIDENTIAL", "companyId": company_ids[7] if len(company_ids) > 7 else None, "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Noi Quy Lao Dong 2026 (Employee Handbook)", "documentNumber": "DOC-2026-005", "revisionNumber": 4, "version": 4, "folderId": folder_ids[0] if folder_ids[0] else None, "status": "PUBLISHED", "classification": "INTERNAL", "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Chinh Sach Bao Mat Thong Tin (InfoSec Policy)", "documentNumber": "DOC-2026-006", "revisionNumber": 2, "version": 2, "folderId": folder_ids[0] if folder_ids[0] else None, "status": "PUBLISHED", "classification": "RESTRICTED", "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API Documentation — Vietnamese NLP Service", "documentNumber": "DOC-2026-007", "revisionNumber": 1, "version": 1, "folderId": folder_ids[2] if len(folder_ids) > 2 and folder_ids[2] else None, "status": "DRAFT", "classification": "INTERNAL", "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Bao Cao Tai Chinh Q1 2026 (Financial Report)", "documentNumber": "DOC-2026-008", "revisionNumber": 1, "version": 1, "folderId": folder_ids[3] if len(folder_ids) > 3 and folder_ids[3] else None, "status": "DRAFT", "classification": "CONFIDENTIAL", "fileType": "XLSX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "NashTech Partnership Agreement Draft", "documentNumber": "DOC-2026-009", "revisionNumber": 1, "version": 1, "folderId": folder_ids[1] if len(folder_ids) > 1 and folder_ids[1] else None, "status": "DRAFT", "classification": "CONFIDENTIAL", "companyId": company_ids[11] if len(company_ids) > 11 else None, "fileType": "DOCX", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Viettel Smart City — Technical Specification", "documentNumber": "DOC-2026-010", "revisionNumber": 1, "version": 1, "folderId": folder_ids[2] if len(folder_ids) > 2 and folder_ids[2] else None, "status": "PUBLISHED", "classification": "INTERNAL", "companyId": company_ids[2] if len(company_ids) > 2 else None, "fileType": "PDF", "createdBy": member_id, "modifiedBy": member_id},
        ]
        doc_ids = []
        for dc in doc_data:
            clean = {k: v for k, v in dc.items() if v is not None}
            did = create(token, "document", clean)
            doc_ids.append(did)
            if did:
                doc_count += 1
                print(f"   + Doc: {dc['title'][:50]}")

        appr_data = [
            {"documentId": doc_ids[0], "approverId": member_id, "status": "APPROVED", "comments": "Reviewed by legal team. All terms acceptable.", "date": "2026-02-10T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[1], "approverId": member_id, "status": "APPROVED", "comments": "NDA standard terms. Valid for 3 years.", "date": "2026-01-25T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[3], "approverId": member_id, "status": "PENDING", "comments": "Waiting for pricing team to finalize rates.", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[5], "approverId": member_id, "status": "APPROVED", "comments": "Updated with new SBV data protection requirements.", "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"documentId": doc_ids[8], "approverId": member_id, "status": "PENDING", "comments": "Legal review in progress. Expected completion April 10.", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ap in appr_data:
            clean = {k: v for k, v in ap.items() if v is not None}
            apid = create(token, "documentApproval", clean)
            if apid:
                doc_count += 1
                print(f"   + Approval: {ap['status']}")

        tmpl_data = [
            {"name": "Hop Dong Dich Vu (MSA Template)", "description": "Standard master services agreement for Vietnamese enterprise clients", "category": "CONTRACT", "content": "HOP DONG DICH VU\n\nHop dong nay duoc ky ket giua...", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "De Xuat Hop Tac (Proposal Template)", "description": "Standard proposal format with pricing tables in VND", "category": "PROPOSAL", "content": "# De Xuat Hop Tac cho {{company_name}}\n\n## Tom Tat\n...", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Thoa Thuan Bao Mat (NDA Template)", "description": "Mutual non-disclosure agreement — Vietnamese/English bilingual", "category": "LEGAL", "content": "THOA THUAN BAO MAT THONG TIN\n(Mutual Non-Disclosure Agreement)\n...", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Technical Specification Template", "description": "Architecture and API spec template for project delivery", "category": "TECHNICAL", "content": "# Technical Specification\n## System Architecture\n...", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for tm in tmpl_data:
            clean = {k: v for k, v in tm.items() if v is not None}
            tid = create(token, "documentTemplate", clean)
            if tid:
                doc_count += 1
                print(f"   + Template: {tm['name'][:40]}")

        module_counts["Document"] = doc_count
        print(f"   Document complete! ({doc_count} records)")
    else:
        print("\nDocument module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Helpdesk Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "helpdesk"):
        print("\nSeeding Helpdesk module...")
        hd_count = 0

        sla_data = [
            {"name": "Enterprise SLA (VIP)", "responseTime": 1, "resolutionTime": 4, "priorityLevel": "URGENT"},
            {"name": "Standard SLA", "responseTime": 4, "resolutionTime": 24, "priorityLevel": "HIGH"},
            {"name": "Basic SLA", "responseTime": 8, "resolutionTime": 48, "priorityLevel": "MEDIUM"},
            {"name": "Internal SLA", "responseTime": 2, "resolutionTime": 8, "priorityLevel": "HIGH"},
        ]
        sla_ids = []
        for sl in sla_data:
            sid = create(token, "sla", sl)
            sla_ids.append(sid)
            if sid:
                hd_count += 1
                print(f"   + SLA: {sl['name']}")

        ticket_data = [
            {"title": "Khong dang nhap duoc sau reset mat khau", "description": "User reports 403 error after using password reset flow. Cleared cookies, still failing.", "priority": "URGENT", "status": "IN_PROGRESS", "category": "BUG", "reporterId": person_ids[0] if person_ids else None, "assigneeId": member_id, "companyId": company_ids[0] if company_ids else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API rate limit exceeded — VNG integration", "description": "Getting 429 errors at ~500 req/min, well under documented 1000 req/min limit.", "priority": "HIGH", "status": "OPEN", "category": "BUG", "reporterId": person_ids[1] if len(person_ids) > 1 else None, "assigneeId": member_id, "companyId": company_ids[1] if len(company_ids) > 1 else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Export CSV — thieu cot cong ty va dien thoai", "description": "When exporting contacts list, company and phone columns missing from CSV.", "priority": "MEDIUM", "status": "OPEN", "category": "BUG", "reporterId": person_ids[2] if len(person_ids) > 2 else None, "assigneeId": member_id, "companyId": company_ids[2] if len(company_ids) > 2 else None, "slaId": sla_ids[1] if len(sla_ids) > 1 and sla_ids[1] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Yeu cau: Ho tro tieng Viet cho chatbot", "description": "Vietnamese NLP chatbot support needed for customer-facing portal.", "priority": "HIGH", "status": "OPEN", "category": "FEATURE_REQUEST", "reporterId": person_ids[3] if len(person_ids) > 3 else None, "companyId": company_ids[3] if len(company_ids) > 3 else None, "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Webhook delivery delays — Techcombank", "description": "Webhooks arriving 30-45 minutes after triggering event. Expected near real-time.", "priority": "HIGH", "status": "IN_PROGRESS", "category": "BUG", "reporterId": person_ids[7] if len(person_ids) > 7 else None, "assigneeId": member_id, "companyId": company_ids[7] if len(company_ids) > 7 else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "SSO not working with Viettel LDAP", "description": "LDAP authentication fails with timeout. Works fine with SAML.", "priority": "HIGH", "status": "WAITING", "category": "INTEGRATION", "reporterId": person_ids[2] if len(person_ids) > 2 else None, "assigneeId": member_id, "companyId": company_ids[2] if len(company_ids) > 2 else None, "slaId": sla_ids[0] if sla_ids[0] else None, "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Dashboard loading slowly — 8+ seconds", "description": "Main dashboard takes 8+ seconds to load. Was under 2 seconds last month.", "priority": "MEDIUM", "status": "RESOLVED", "category": "PERFORMANCE", "reporterId": person_ids[9] if len(person_ids) > 9 else None, "assigneeId": member_id, "companyId": company_ids[9] if len(company_ids) > 9 else None, "slaId": sla_ids[2] if len(sla_ids) > 2 and sla_ids[2] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Bulk import loi khi > 10K records", "description": "CSV import crashes browser tab with files over 10,000 rows.", "priority": "MEDIUM", "status": "OPEN", "category": "BUG", "reporterId": person_ids[11] if len(person_ids) > 11 else None, "assigneeId": member_id, "companyId": company_ids[11] if len(company_ids) > 11 else None, "slaId": sla_ids[2] if len(sla_ids) > 2 and sla_ids[2] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Yeu cau: VNPay payment gateway integration", "description": "Need native VNPay integration for invoice payments in the platform.", "priority": "HIGH", "status": "NEW", "category": "FEATURE_REQUEST", "reporterId": person_ids[5] if len(person_ids) > 5 else None, "companyId": company_ids[5] if len(company_ids) > 5 else None, "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Email notifications khong nhan duoc", "description": "No email notifications for 3 days. Checked spam folder. Nothing.", "priority": "HIGH", "status": "RESOLVED", "category": "BUG", "reporterId": person_ids[4] if len(person_ids) > 4 else None, "assigneeId": member_id, "companyId": company_ids[4] if len(company_ids) > 4 else None, "slaId": sla_ids[1] if len(sla_ids) > 1 and sla_ids[1] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Report filter khong lam viec voi ngay VN", "description": "Date filter uses MM/DD/YYYY format. Vietnamese users expect DD/MM/YYYY.", "priority": "MEDIUM", "status": "OPEN", "category": "BUG", "reporterId": person_ids[10] if len(person_ids) > 10 else None, "assigneeId": member_id, "companyId": company_ids[10] if len(company_ids) > 10 else None, "slaId": sla_ids[2] if len(sla_ids) > 2 and sla_ids[2] else None, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Yeu cau: Multi-branch reporting HCMC + HN", "description": "Need consolidated reporting across Ho Chi Minh City and Hanoi branches.", "priority": "MEDIUM", "status": "NEW", "category": "FEATURE_REQUEST", "reporterId": person_ids[8] if len(person_ids) > 8 else None, "companyId": company_ids[8] if len(company_ids) > 8 else None, "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
        ]
        ticket_ids = []
        for tk in ticket_data:
            clean = {k: v for k, v in tk.items() if v is not None}
            tid = create(token, "ticket", clean)
            ticket_ids.append(tid)
            if tid:
                hd_count += 1
                print(f"   + Ticket: {tk['title'][:50]}")

        kb_data = [
            {"title": "Huong Dan Bat Dau (Getting Started)", "content": "Chao mung den voi BPMS! Huong dan nay giup ban cai dat workspace, cau hinh module, va nhap du lieu dau tien...", "category": "GETTING_STARTED", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 2150, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "API Authentication Guide", "content": "BPMS uses JWT-based authentication. Step 1: Get login token. Step 2: Exchange for access token...", "category": "API", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 980, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Khac Phuc Loi SSO (SSO Troubleshooting)", "content": "Cac loi SSO thuong gap: 1. Certificate khong khop — dam bao SHA256. 2. Audience URI phai chinh xac...", "category": "TROUBLESHOOTING", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 545, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "VNPay Integration Best Practices", "content": "Recommended: Use IPN callback with retry logic. Validate HMAC signature. Set timeout 30s...", "category": "INTEGRATION", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 320, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Huong Dan Nhap/Xuat Du Lieu (Import/Export)", "content": "Cac dinh dang ho tro: CSV, JSON, XLSX. Kich thuoc toi da: 50MB. Voi du lieu lon, dung streaming API...", "category": "GUIDES", "status": "PUBLISHED", "classification": "PUBLIC", "viewCount": 780, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Vietnamese Date/Number Formatting", "content": "Configure Vietnamese locale: DD/MM/YYYY dates, dot as thousands separator (1.000.000), VND currency...", "category": "GUIDES", "status": "DRAFT", "classification": "INTERNAL", "viewCount": 120, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for kb in kb_data:
            clean = {k: v for k, v in kb.items() if v is not None}
            kid = create(token, "knowledgeBase", clean)
            if kid:
                hd_count += 1
                print(f"   + KB: {kb['title'][:40]}")

        fb_data = [
            {"comment": "Workflow builder rat tuyet voi! Tiet kiem hang gio cau hinh thu cong.", "rating": 5, "date": "2026-03-25T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Tim kiem toan cuc cham voi 50K+ records. Can tich hop Elasticsearch.", "rating": 3, "date": "2026-03-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Huong dan bat dau hay nhung can them video tutorial tieng Viet.", "rating": 4, "date": "2026-03-15T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Chon 100+ records va sua field phai luu tung cai. Can bulk edit.", "rating": 2, "date": "2026-03-10T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Van de duoc giai quyet trong 30 phut. Ky su ho tro rat chuyen nghiep.", "rating": 5, "date": "2026-03-05T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Can mobile app cho nhan vien di cong tac. Responsive design chua du.", "rating": 3, "date": "2026-03-01T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "Tich hop VNPay/MoMo se giup rat nhieu cho thanh toan hoa don.", "rating": 4, "date": "2026-02-25T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
            {"comment": "He thong on dinh. Da chay 3 thang khong gap van de gi nghiem trong.", "rating": 5, "date": "2026-02-20T00:00:00Z", "classification": "PUBLIC", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for fb in fb_data:
            clean = {k: v for k, v in fb.items() if v is not None}
            fid = create(token, "customerFeedback", clean)
            if fid:
                hd_count += 1
                print(f"   + Feedback: rating {fb['rating']}")

        # Ticket Comments
        tc_data = [
            {"body": "Da kiem tra log server. Loi 403 do JWT token expired sau password reset. Dang fix.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Confirmed rate limit bug. Nginx config had lower limit than documented. Updating.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "CSV export fix deployed to staging. Testing with 5000 records.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Webhook delay caused by queue backlog. Increased worker threads from 4 to 16.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Viettel LDAP requires TLS 1.3. Our client was using TLS 1.2. Updated config.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Dashboard perf fix: added database index on workspace_id + created_at. Load time now 1.2s.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Investigating bulk import. Browser runs out of memory on large CSV. Need server-side processing.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Email issue was SendGrid API key rotation. New key deployed, notifications working again.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Date filter fix in progress. Adding locale-aware date parsing for DD/MM/YYYY.", "createdBy": member_id, "modifiedBy": member_id},
            {"body": "Vietnamese chatbot NLP feature added to Q3 roadmap. Estimated delivery August 2026.", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for tc in tc_data:
            clean = {k: v for k, v in tc.items() if v is not None}
            tcid = create(token, "ticketComment", clean)
            if tcid:
                hd_count += 1
                print(f"   + TicketComment: {tc['body'][:40]}...")

        module_counts["Helpdesk"] = hd_count
        print(f"   Helpdesk complete! ({hd_count} records)")
    else:
        print("\nHelpdesk module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Procurement Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "procurement"):
        print("\nSeeding Procurement module...")
        proc_count = 0

        vendor_data = [
            {"name": "AWS Vietnam", "contactName": "AWS Sales Vietnam", "contactEmail": "aws-vn@amazon.com", "contactPhone": "+84-28-7301-0000", "address": "Saigon Centre, 67 Le Loi, Q.1, HCMC", "category": "CLOUD", "rating": 5, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Google Cloud Vietnam", "contactName": "Google Cloud Sales", "contactEmail": "gcp-vn@google.com", "contactPhone": "+84-28-7301-0001", "address": "Bitexco Tower, 2 Hai Trieu, Q.1, HCMC", "category": "CLOUD", "rating": 5, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Microsoft Azure Vietnam", "contactName": "Azure Enterprise", "contactEmail": "azure-vn@microsoft.com", "contactPhone": "+84-28-7301-0002", "address": "Vincom Center, 72 Le Thanh Ton, Q.1, HCMC", "category": "CLOUD", "rating": 4, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Cloudflare", "contactName": "Cloudflare Enterprise", "contactEmail": "enterprise@cloudflare.com", "contactPhone": "+1-888-993-5273", "address": "101 Townsend St, San Francisco, CA", "category": "SECURITY", "rating": 5, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "DigitalOcean", "contactName": "DO Enterprise", "contactEmail": "enterprise@digitalocean.com", "contactPhone": "+1-888-890-6714", "address": "101 Avenue of Americas, NY", "category": "CLOUD", "rating": 4, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Alibaba Cloud", "contactName": "Alicloud ASEAN", "contactEmail": "intl-sales@alibabacloud.com", "contactPhone": "+65-6326-0688", "address": "One Raffles Quay, Singapore", "category": "CLOUD", "rating": 3, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        vendor_ids = []
        for v in vendor_data:
            clean = {k: v_val for k, v_val in v.items() if v_val is not None}
            vid = create(token, "vendor", clean)
            vendor_ids.append(vid)
            if vid:
                proc_count += 1
                print(f"   + Vendor: {v['name']}")

        pr_data = [
            {"title": "AWS Reserved Instances 2026-2029", "description": "3-year reserved instances for production workloads — Singapore region", "requesterId": member_id, "total": 3800000000, "status": "APPROVED", "requestDate": "2026-03-01T00:00:00Z", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "GPU Cloud for AI Training (Lambda Labs)", "description": "8x A100 GPU instances for Vietnamese NLP model training — 6 months", "requesterId": member_id, "total": 1500000000, "status": "SUBMITTED", "requestDate": "2026-03-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Google Workspace annual renewal", "description": "50 seats Google Workspace Business Plus", "requesterId": member_id, "total": 85000000, "status": "APPROVED", "requestDate": "2026-02-15T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Cloudflare Enterprise Plan", "description": "WAF, DDoS protection, CDN for all production services", "requesterId": member_id, "total": 120000000, "status": "APPROVED", "requestDate": "2026-01-10T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Office expansion HCMC Q.7", "description": "New 200m2 office space in Phu My Hung for growing engineering team", "requesterId": member_id, "total": 2400000000, "status": "SUBMITTED", "requestDate": "2026-03-20T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "CyStack Security Audit 2026", "description": "Annual pen testing and vulnerability assessment", "requesterId": member_id, "total": 150000000, "status": "APPROVED", "requestDate": "2026-02-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "MacBook Pro fleet renewal (20 units)", "description": "Replace aging MacBook Pro 2022 models for engineering team", "requesterId": member_id, "total": 1300000000, "status": "DRAFT", "requestDate": "2026-03-25T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Alibaba Cloud CDN for ASEAN expansion", "description": "CDN nodes in Singapore, Bangkok, Jakarta for <50ms latency", "requesterId": member_id, "total": 200000000, "status": "SUBMITTED", "requestDate": "2026-04-01T00:00:00Z", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for prq in pr_data:
            clean = {k: v for k, v in prq.items() if v is not None}
            prid = create(token, "purchaseRequest", clean)
            if prid:
                proc_count += 1
                print(f"   + PR: {prq['title'][:40]}")

        contract_data = [
            {"title": "AWS Enterprise Agreement 2026-2029", "vendorId": vendor_ids[0] if vendor_ids[0] else None, "startDate": "2026-01-01T00:00:00Z", "endDate": "2028-12-31T00:00:00Z", "value": 3800000000, "status": "ACTIVE", "classification": "CONFIDENTIAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Google Workspace Annual", "vendorId": vendor_ids[1] if len(vendor_ids) > 1 and vendor_ids[1] else None, "startDate": "2026-01-15T00:00:00Z", "endDate": "2027-01-14T00:00:00Z", "value": 85000000, "status": "ACTIVE", "classification": "INTERNAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Cloudflare Enterprise", "vendorId": vendor_ids[3] if len(vendor_ids) > 3 and vendor_ids[3] else None, "startDate": "2026-01-01T00:00:00Z", "endDate": "2026-12-31T00:00:00Z", "value": 120000000, "status": "ACTIVE", "classification": "INTERNAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "CyStack Security Assessment 2026", "vendorId": vendor_ids[3] if len(vendor_ids) > 3 and vendor_ids[3] else None, "startDate": "2026-02-01T00:00:00Z", "endDate": "2026-04-30T00:00:00Z", "value": 150000000, "status": "ACTIVE", "classification": "CONFIDENTIAL", "autoRenew": False, "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Alibaba Cloud ASEAN CDN", "vendorId": vendor_ids[5] if len(vendor_ids) > 5 and vendor_ids[5] else None, "startDate": "2026-05-01T00:00:00Z", "endDate": "2027-04-30T00:00:00Z", "value": 200000000, "status": "DRAFT", "classification": "INTERNAL", "autoRenew": True, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for ct in contract_data:
            clean = {k: v for k, v in ct.items() if v is not None}
            ctid = create(token, "contract", clean)
            if ctid:
                proc_count += 1
                print(f"   + Contract: {ct['title'][:40]}")

        rfq_data = [
            {"title": "GPU Cloud Comparison — Lambda vs CoreWeave", "description": "Compare pricing and availability for AI training workloads", "status": "SENT", "deadline": "2026-04-15T00:00:00Z", "itemsRequested": "8x A100 instances, spot pricing, 6-month commitment options", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Office Space Phu My Hung Q.7", "description": "200m2+ office space for engineering team expansion", "status": "SENT", "deadline": "2026-04-30T00:00:00Z", "itemsRequested": "200m2 office, 24/7 access, fiber internet, backup generator", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Managed SOC Service 24/7", "description": "24/7 Security Operations Center monitoring for production infrastructure", "status": "DRAFT", "deadline": "2026-05-15T00:00:00Z", "itemsRequested": "24/7 SOC monitoring, incident response SLA 15min, monthly reporting", "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"title": "Standing Desk + Ergonomic Chairs (30 sets)", "description": "New furniture for HCMC Q.7 office expansion", "status": "SENT", "deadline": "2026-05-01T00:00:00Z", "itemsRequested": "Standing desks x30, ergonomic chairs x30, monitor arms x30", "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for rq in rfq_data:
            clean = {k: v for k, v in rq.items() if v is not None}
            rqid = create(token, "rfq", clean)
            if rqid:
                proc_count += 1
                print(f"   + RFQ: {rq['title'][:40]}")

        module_counts["Procurement"] = proc_count
        print(f"   Procurement complete! ({proc_count} records)")
    else:
        print("\nProcurement module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Marketing Module
    # ══════════════════════════════════════════════════════════════
    if check_module_installed(token, "marketing"):
        print("\nSeeding Marketing module...")
        mkt_count = 0

        camp_data = [
            {"name": "Tet Nguyen Dan 2026", "description": "Tet holiday campaign — thank-you emails, gift announcements, new year wishes to all clients", "status": "COMPLETED", "startDate": "2026-01-15T00:00:00Z", "endDate": "2026-02-10T00:00:00Z", "budget": 100000000, "campaignType": "EMAIL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Vietnam Tech Summit 2026", "description": "Booth, presentations, and lead generation at VTS HCMC May 15-16", "status": "ACTIVE", "startDate": "2026-04-01T00:00:00Z", "endDate": "2026-05-31T00:00:00Z", "budget": 250000000, "campaignType": "EVENT", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "AI Workshop Series", "description": "Monthly hands-on AI workshops for enterprise decision makers in HCMC and Hanoi", "status": "ACTIVE", "startDate": "2026-03-01T00:00:00Z", "endDate": "2026-06-30T00:00:00Z", "budget": 80000000, "campaignType": "EVENT", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Partner Webinar — NashTech ASEAN", "description": "Joint webinar with NashTech targeting Singapore and Malaysia enterprises", "status": "DRAFT", "startDate": "2026-05-01T00:00:00Z", "endDate": "2026-05-31T00:00:00Z", "budget": 30000000, "campaignType": "SOCIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "AI Platform v2 Product Launch", "description": "Multi-channel launch campaign for AI Platform v2 — Vietnamese NLP features", "status": "DRAFT", "startDate": "2026-06-15T00:00:00Z", "endDate": "2026-07-31T00:00:00Z", "budget": 200000000, "campaignType": "ADS", "createdBy": member_id, "modifiedBy": member_id},
        ]
        camp_ids = []
        for cm in camp_data:
            clean = {k: v for k, v in cm.items() if v is not None}
            cid = create(token, "campaign", clean)
            camp_ids.append(cid)
            if cid:
                mkt_count += 1
                print(f"   + Campaign: {cm['name']}")

        lead_data = [
            {"nameFirstName": "Nguyen", "nameLastName": "Thi Hong", "email": "hong.nguyen@startup.vn", "source": "WEBINAR", "status": "NEW", "score": 85, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Tran", "nameLastName": "Quoc Hung", "email": "hung.tran@bigbank.vn", "source": "ORGANIC", "status": "CONTACTED", "score": 92, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Le", "nameLastName": "Van Tai", "email": "tai.le@logistics.vn", "source": "REFERRAL", "status": "QUALIFIED", "score": 78, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Pham", "nameLastName": "Thi Dung", "email": "dung.pham@retailvn.com", "source": "CONTENT", "status": "NEW", "score": 65, "campaignId": camp_ids[1] if len(camp_ids) > 1 and camp_ids[1] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Hoang", "nameLastName": "Minh Quan", "email": "quan.hoang@insuretech.vn", "source": "WEBINAR", "status": "CONTACTED", "score": 88, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Vo", "nameLastName": "Dinh Phuc", "email": "phuc.vo@govtech.gov.vn", "source": "PAID_ADS", "status": "QUALIFIED", "score": 72, "campaignId": camp_ids[4] if len(camp_ids) > 4 and camp_ids[4] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Do", "nameLastName": "Thanh Tam", "email": "tam.do@edtech.vn", "source": "ORGANIC", "status": "CONVERTED", "score": 95, "assignedTo": member_id, "classification": "CONFIDENTIAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Bui", "nameLastName": "Thi Lan Anh", "email": "lananh.bui@pharma.vn", "source": "REFERRAL", "status": "NEW", "score": 70, "campaignId": camp_ids[3] if len(camp_ids) > 3 and camp_ids[3] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Dang", "nameLastName": "Van Lam", "email": "lam.dang@construtech.vn", "source": "CONTENT", "status": "LOST", "score": 45, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Ngo", "nameLastName": "Bao Chau", "email": "chau.ngo@sgfintech.com", "source": "WEBINAR", "status": "CONTACTED", "score": 80, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Nguyen", "nameLastName": "Anh Dung", "email": "dung.nguyen@mediagroup.vn", "source": "PAID_ADS", "status": "NEW", "score": 60, "campaignId": camp_ids[4] if len(camp_ids) > 4 and camp_ids[4] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Tran", "nameLastName": "Thi Ngoc Anh", "email": "ngocanh.tran@realestate.vn", "source": "REFERRAL", "status": "CONTACTED", "score": 75, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Lim", "nameLastName": "Wei Ming", "email": "weiming.lim@sgtech.sg", "source": "WEBINAR", "status": "NEW", "score": 82, "campaignId": camp_ids[3] if len(camp_ids) > 3 and camp_ids[3] else None, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Somchai", "nameLastName": "Rattanakorn", "email": "somchai@bkktech.co.th", "source": "ORGANIC", "status": "NEW", "score": 55, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
            {"nameFirstName": "Rizal", "nameLastName": "Hakim", "email": "rizal@jakartadigital.id", "source": "CONTENT", "status": "NEW", "score": 48, "assignedTo": member_id, "classification": "INTERNAL", "createdBy": member_id, "modifiedBy": member_id},
        ]
        lead_ids = []
        for ld in lead_data:
            clean = {k: v for k, v in ld.items() if v is not None}
            lid = create(token, "lead", clean)
            lead_ids.append(lid)
            if lid:
                mkt_count += 1
                print(f"   + Lead: {ld['nameFirstName']} {ld['nameLastName']} ({ld['status']})")

        et_data = [
            {"name": "Chao Mung — Day 1 Welcome", "subject": "Chao mung ban den voi BPMS!", "body": "Xin chao {{first_name}},\n\nChao mung ban den voi BPMS! Day la 3 buoc de bat dau...", "category": "ONBOARDING", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "San Pham Moi — Monthly Newsletter", "subject": "Co gi moi tren BPMS — Thang {{month}} {{year}}", "body": "Xin chao {{first_name}},\n\nDay la nhung tinh nang moi trong thang:\n\n1. AI Platform v2\n2. Vietnamese NLP\n...", "category": "NEWSLETTER", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Re-engagement — Inactive 30 Days", "subject": "Chung toi nho ban, {{first_name}}!", "body": "Xin chao {{first_name}},\n\nBan chua dang nhap 30 ngay. Day la nhung gi ban dang bo lo...", "category": "RETENTION", "status": "DRAFT", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Tet Greeting Template", "subject": "Chuc Mung Nam Moi 2026 — Happy Lunar New Year!", "body": "Kinh gui {{first_name}},\n\nNhan dip Tet Nguyen Dan 2026, VietTech Solutions kinh chuc...", "category": "SEASONAL", "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for et in et_data:
            clean = {k: v for k, v in et.items() if v is not None}
            etid = create(token, "emailTemplate", clean)
            if etid:
                mkt_count += 1
                print(f"   + EmailTemplate: {et['name']}")

        aud_data = [
            {"name": "Vietnam Enterprise (500+ employees)", "description": "Vietnamese companies with 500+ employees and 100B+ VND revenue", "criteria": "country = VN AND employees >= 500 AND revenue >= 100000000000", "size": 85, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "ASEAN Tech Leaders", "description": "CTOs and VP Engineering in Singapore, Thailand, Indonesia tech companies", "criteria": "region = ASEAN AND title IN (CTO, VP Engineering) AND industry = tech", "size": 42, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "AI Workshop Attendees", "description": "People who attended any AI workshop session in 2026", "criteria": "event_type = ai_workshop AND year = 2026", "size": 120, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
            {"name": "Churned — Last 90 Days", "description": "Customers who cancelled subscription in the last 90 days", "criteria": "status = cancelled AND cancel_date >= now() - 90d", "size": 8, "status": "ACTIVE", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for au in aud_data:
            clean = {k: v for k, v in au.items() if v is not None}
            auid = create(token, "audience", clean)
            if auid:
                mkt_count += 1
                print(f"   + Audience: {au['name']}")

        conv_data = [
            {"leadId": lead_ids[6] if len(lead_ids) > 6 and lead_ids[6] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-02-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[6] if len(lead_ids) > 6 and lead_ids[6] else None, "conversionType": "PURCHASE", "value": 5000000, "date": "2026-03-01T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[0] if lead_ids[0] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-15T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[1] if len(lead_ids) > 1 and lead_ids[1] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-20T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[4] if len(lead_ids) > 4 and lead_ids[4] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "SUBSCRIPTION", "value": 2000000, "date": "2026-03-25T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[5] if len(lead_ids) > 5 and lead_ids[5] else None, "campaignId": camp_ids[4] if len(camp_ids) > 4 and camp_ids[4] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-28T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[2] if len(lead_ids) > 2 and lead_ids[2] else None, "conversionType": "PURCHASE", "value": 3500000, "date": "2026-03-10T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[9] if len(lead_ids) > 9 and lead_ids[9] else None, "campaignId": camp_ids[2] if len(camp_ids) > 2 and camp_ids[2] else None, "conversionType": "SUBSCRIPTION", "value": 2000000, "date": "2026-04-01T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[12] if len(lead_ids) > 12 and lead_ids[12] else None, "campaignId": camp_ids[3] if len(camp_ids) > 3 and camp_ids[3] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-04-02T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[11] if len(lead_ids) > 11 and lead_ids[11] else None, "conversionType": "SIGNUP", "value": 0, "date": "2026-03-30T00:00:00Z", "createdBy": member_id, "modifiedBy": member_id},
        ]
        for cv in conv_data:
            clean = {k: v for k, v in cv.items() if v is not None}
            cvid = create(token, "conversion", clean)
            if cvid:
                mkt_count += 1
                print(f"   + Conversion: {cv['conversionType']}")

        # Lead Activities
        la_data = [
            {"leadId": lead_ids[0] if lead_ids[0] else None, "activityType": "EMAIL_OPENED", "source": "AI Workshop invite", "details": "Opened workshop invitation email 3 times", "score": 5, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[1] if len(lead_ids) > 1 and lead_ids[1] else None, "activityType": "PAGE_VIEW", "source": "Website", "details": "Viewed pricing page 5 times in 2 days", "score": 10, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[2] if len(lead_ids) > 2 and lead_ids[2] else None, "activityType": "MEETING", "source": "Referral from FPT", "details": "30-min discovery call. Interested in logistics workflow automation.", "score": 15, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[4] if len(lead_ids) > 4 and lead_ids[4] else None, "activityType": "DEMO", "source": "AI Workshop HCMC", "details": "Attended AI workshop. Asked detailed questions about Vietnamese NLP.", "score": 20, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[6] if len(lead_ids) > 6 and lead_ids[6] else None, "activityType": "SIGNUP", "source": "Organic", "details": "Signed up for free trial. Completed onboarding in 2 hours.", "score": 25, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[9] if len(lead_ids) > 9 and lead_ids[9] else None, "activityType": "EMAIL_CLICKED", "source": "Monthly newsletter", "details": "Clicked on AI Platform v2 announcement link", "score": 8, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[12] if len(lead_ids) > 12 and lead_ids[12] else None, "activityType": "MEETING", "source": "NashTech referral", "details": "Intro call with Singapore fintech CTO. Interested in compliance module.", "score": 15, "createdBy": member_id, "modifiedBy": member_id},
            {"leadId": lead_ids[0] if lead_ids[0] else None, "activityType": "DEMO", "source": "AI Workshop follow-up", "details": "1-on-1 demo of workflow builder. Very impressed with Vietnamese NLP.", "score": 20, "createdBy": member_id, "modifiedBy": member_id},
        ]
        for la in la_data:
            clean = {k: v for k, v in la.items() if v is not None}
            laid = create(token, "leadActivity", clean)
            if laid:
                mkt_count += 1
                print(f"   + LeadActivity: {la['activityType']}")

        module_counts["Marketing"] = mkt_count
        print(f"   Marketing complete! ({mkt_count} records)")
    else:
        print("\nMarketing module not installed — skipping")

    # ══════════════════════════════════════════════════════════════
    # Final Summary
    # ══════════════════════════════════════════════════════════════
    print(f"\n{'='*60}")
    seed_workflows(token)

    crm_count = len([c for c in company_ids if c]) + len([p for p in person_ids if p]) + len(OPPORTUNITIES_TEMPLATE) + len(QUOTES_TEMPLATE)
    print(f"\nDone! Created:")
    print(f"  CRM:")
    print(f"    {len([c for c in company_ids if c])} companies")
    print(f"    {len([p for p in person_ids if p])} people")
    print(f"    {len(OPPORTUNITIES_TEMPLATE)} opportunities")
    print(f"    {len(QUOTES_TEMPLATE)} quotes")
    for mod_name, mod_count in module_counts.items():
        print(f"  {mod_name}: {mod_count} records")
    total_modules = sum(module_counts.values())
    print(f"  ──────────────────────")
    print(f"  Total: {crm_count + total_modules} records")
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
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve quote for {{record.name}}", "vi": "Phe duyet bao gia cho {{record.name}}"}}, "position": {"x": 250, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "invoice", "fields": {"quoteId": "{{var.a1.id}}", "companyId": "{{record.companyId}}", "totalAmount": "{{record.amount}}", "status": "DRAFT"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Invoice created for {{record.name}} — {{record.amount}} VND", "vi": "Hoa don da tao cho {{record.name}} — {{record.amount}} VND"}}, "position": {"x": 250, "y": 650}},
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
            "name": "High-Value Deal Escalation (>2B VND)",
            "description": "When opportunity amount > 2B VND, require VP approval and notify sales director",
            "moduleName": "crm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "opportunity"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "opportunity"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "amount", "operator": "gt", "value": "2000000000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP Approval: {{record.name}} ({{record.amount}} VND)", "vi": "Phe duyet VP: {{record.name}} ({{record.amount}} VND)"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Follow up on {{record.name}}", "vi": "Theo doi {{record.name}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "high"}, "position": {"x": 400, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "High-value deal: {{record.name}} — {{record.amount}} VND needs VP approval", "vi": "Hop dong lon: {{record.name}} — {{record.amount}} VND can VP phe duyet"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "New opportunity assigned: {{record.name}}", "vi": "Co hoi moi duoc giao: {{record.name}}"}}, "position": {"x": 400, "y": 500}},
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
            "description": "When lead score exceeds 80, auto-qualify and create CRM opportunity",
            "moduleName": "crm",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "lead"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "lead"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "score", "operator": "gte", "value": "80"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "lead", "fields": {"status": "QUALIFIED"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "opportunity", "fields": {"name": "{{record.name}} — Converted Lead", "stage": "INCOMING"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Lead {{record.name}} qualified (score: {{record.score}}) — opportunity created", "vi": "Khach hang tiem nang {{record.name}} dat chuan (diem: {{record.score}}) — co hoi da tao"}}, "position": {"x": 100, "y": 650}},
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
            "name": "Leave Request → Manager Approval",
            "description": "Route leave through manager, update status, notify employee",
            "moduleName": "hrm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "leaveRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "leaveRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 72, "title": {"en": "Leave: {{record.reason}} ({{record.startDate}} to {{record.endDate}})", "vi": "Nghi phep: {{record.reason}} ({{record.startDate}} den {{record.endDate}})"}}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "leaveRequest", "fields": {"status": "Approved"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Leave approved: {{record.reason}}", "vi": "Don nghi phep da duoc duyet: {{record.reason}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "leaveRequest", "fields": {"status": "Rejected"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Leave rejected: {{record.reason}}", "vi": "Don nghi phep bi tu choi: {{record.reason}}"}}, "position": {"x": 400, "y": 500}},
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
        {
            "name": "Employee Onboarding Checklist",
            "description": "New employee → parallel tasks → 90-day probation review",
            "moduleName": "hrm",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "employee"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "employee"}, "position": {"x": 250, "y": 50}},
                    {"id": "p1", "type": "parallel", "data": {}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Setup workstation for {{record.name}}", "vi": "Chuan bi may tinh cho {{record.name}}"}, "assignTo": "specific_user", "dueInDays": 2, "priority": "high"}, "position": {"x": 50, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Create accounts for {{record.name}}", "vi": "Tao tai khoan cho {{record.name}}"}, "assignTo": "specific_user", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 250, "y": 350}},
                    {"id": "a3", "type": "createTask", "data": {"title": {"en": "Schedule orientation for {{record.name}}", "vi": "Len lich dinh huong cho {{record.name}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "normal"}, "position": {"x": 450, "y": 350}},
                    {"id": "w1", "type": "timer", "data": {"hours": 2160, "description": "Wait 90 days for probation review"}, "position": {"x": 250, "y": 500}},
                    {"id": "a4", "type": "createRecord", "data": {"objectName": "performanceReview", "fields": {"employeeId": "{{record.id}}", "period": "Probation (90 days)", "status": "DRAFT"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a5", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "90-day probation review due for {{record.name}}", "vi": "Danh gia thu viec 90 ngay cho {{record.name}}"}}, "position": {"x": 250, "y": 800}},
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
            "description": "New issue → if CRITICAL → escalate to PM + urgent task, else assign normally",
            "moduleName": "project",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "issue"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "issue"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "priority", "operator": "eq", "value": "CRITICAL"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "URGENT: {{record.title}}", "vi": "KHAN CAP: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "CRITICAL issue: {{record.title}}", "vi": "Van de NGHIEM TRONG: {{record.title}}"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "createTask", "data": {"title": {"en": "Resolve: {{record.title}}", "vi": "Xu ly: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 5, "priority": "normal"}, "position": {"x": 400, "y": 350}},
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
            "description": "Change request → if high impact needs VP approval, else manager → implement",
            "moduleName": "project",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "changeRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "changeRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "impact", "operator": "eq", "value": "HIGH"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP: Approve {{record.title}}", "vi": "VP: Duyet {{record.title}}"}}, "position": {"x": 100, "y": 350}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve: {{record.title}}", "vi": "Duyet: {{record.title}}"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "changeRequest", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Implement: {{record.title}}", "vi": "Trien khai: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 7, "priority": "high"}, "position": {"x": 250, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "h2", "sourceHandle": "false"},
                    {"id": "e4", "source": "h1", "target": "a1"},
                    {"id": "e5", "source": "h2", "target": "a1"},
                    {"id": "e6", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Finance (2) ──────────────────────────────────
        {
            "name": "Invoice Approval → Journal Entry (VND)",
            "description": "Invoice > 100M VND needs finance director approval → create journal entry",
            "moduleName": "finance",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "invoice"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "invoice"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "total", "operator": "gt", "value": "100000000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Approve {{record.invoiceNumber}} — {{record.total}} VND", "vi": "Duyet {{record.invoiceNumber}} — {{record.total}} VND"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a0", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "invoice", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a1", "type": "createRecord", "data": {"objectName": "journalEntry", "fields": {"description": "Invoice {{record.invoiceNumber}}", "status": "POSTED", "totalDebit": "{{record.total}}", "totalCredit": "{{record.total}}"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Invoice {{record.invoiceNumber}} approved — {{record.total}} VND", "vi": "Hoa don {{record.invoiceNumber}} da duyet — {{record.total}} VND"}}, "position": {"x": 250, "y": 800}},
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
            "name": "Expense Approval Chain (VND)",
            "description": "Expense > 50M VND needs manager + finance approval, else manager only",
            "moduleName": "finance",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "expense"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "expense"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "amount", "operator": "gt", "value": "50000000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Manager: Approve {{record.amount}} VND", "vi": "Quan ly: Duyet {{record.amount}} VND"}}, "position": {"x": 100, "y": 350}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Finance: Approve {{record.amount}} VND", "vi": "Tai chinh: Duyet {{record.amount}} VND"}}, "position": {"x": 100, "y": 500}},
                    {"id": "h3", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "Approve {{record.amount}} VND", "vi": "Duyet {{record.amount}} VND"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "expense", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "h3", "sourceHandle": "false"},
                    {"id": "e4", "source": "h1", "target": "h2"},
                    {"id": "e5", "source": "h2", "target": "a1"},
                    {"id": "e6", "source": "h3", "target": "a1"},
                ]
            },
        },
        # ── Inventory (2) ────────────────────────────────
        {
            "name": "Low Stock Alert",
            "description": "Stock movement → notify warehouse manager → create review task",
            "moduleName": "inventory",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "stockMovement"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "stockMovement"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "Stock movement: {{record.quantity}} — {{record.reference}}", "vi": "Nhap xuat kho: {{record.quantity}} — {{record.reference}}"}}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Review stock: {{record.reference}}", "vi": "Kiem tra ton kho: {{record.reference}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "normal"}, "position": {"x": 250, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "a2"},
                ]
            },
        },
        {
            "name": "PO Confirmed → Receive Goods",
            "description": "PO confirmed → create receiving task → notify warehouse",
            "moduleName": "inventory",
            "triggerType": "fieldChanged",
            "triggerConfig": {"objectName": "purchaseOrder", "fieldName": "status", "toValue": "CONFIRMED"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "fieldChanged", "data": {"objectName": "purchaseOrder", "fieldName": "status"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Receive goods: {{record.orderNumber}}", "vi": "Nhan hang: {{record.orderNumber}}"}, "assignTo": "record_owner", "dueInDays": 5, "priority": "high"}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "manager", "message": {"en": "PO {{record.orderNumber}} confirmed", "vi": "Don hang {{record.orderNumber}} xac nhan"}}, "position": {"x": 250, "y": 350}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "a1"},
                    {"id": "e2", "source": "a1", "target": "a2"},
                ]
            },
        },
        # ── Document (1) ─────────────────────────────────
        {
            "name": "Document Review & Approval",
            "description": "Document submitted → approval → update status → notify author",
            "moduleName": "document",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "documentApproval"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "documentApproval"}, "position": {"x": 250, "y": 50}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 72, "title": {"en": "Review document", "vi": "Xem xet tai lieu"}}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "documentApproval", "fields": {"status": "Approved"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Document approved", "vi": "Tai lieu da duyet"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "documentApproval", "fields": {"status": "Rejected"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Document rejected — please revise", "vi": "Tai lieu bi tu choi — vui long sua"}}, "position": {"x": 400, "y": 500}},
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
            "description": "New ticket → if critical set urgent SLA → else normal → notify assignee",
            "moduleName": "helpdesk",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "ticket"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "ticket"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "priority", "operator": "eq", "value": "CRITICAL"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "URGENT: {{record.title}}", "vi": "KHAN CAP: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 1, "priority": "urgent"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Respond: {{record.title}}", "vi": "Phan hoi: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 3, "priority": "normal"}, "position": {"x": 400, "y": 350}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Ticket assigned: {{record.title}}", "vi": "Phieu duoc giao: {{record.title}}"}}, "position": {"x": 250, "y": 500}},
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
            "description": "Ticket resolved → wait 24h → send satisfaction survey",
            "moduleName": "helpdesk",
            "triggerType": "fieldChanged",
            "triggerConfig": {"objectName": "ticket", "fieldName": "status", "toValue": "RESOLVED"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "fieldChanged", "data": {"objectName": "ticket", "fieldName": "status"}, "position": {"x": 250, "y": 50}},
                    {"id": "w1", "type": "timer", "data": {"hours": 24, "description": "Wait 24h before survey"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Send survey: {{record.title}}", "vi": "Gui khao sat: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 2, "priority": "normal"}, "position": {"x": 250, "y": 350}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Ticket resolved: {{record.title}}. How was your experience?", "vi": "Phieu ho tro da giai quyet: {{record.title}}. Trai nghiem cua ban the nao?"}}, "position": {"x": 250, "y": 500}},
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
            "name": "Purchase Request → Approval → PO",
            "description": "PR > 100M VND needs VP approval, else manager → create PO",
            "moduleName": "procurement",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "purchaseRequest"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "purchaseRequest"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "total", "operator": "gt", "value": "100000000"}, "position": {"x": 250, "y": 200}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "VP: PR {{record.total}} VND — {{record.title}}", "vi": "VP: Yeu cau mua {{record.total}} VND — {{record.title}}"}}, "position": {"x": 100, "y": 350}},
                    {"id": "h2", "type": "approval", "data": {"approver": "manager", "timeoutHours": 48, "title": {"en": "PR {{record.total}} VND — {{record.title}}", "vi": "Yeu cau mua {{record.total}} VND — {{record.title}}"}}, "position": {"x": 400, "y": 350}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "purchaseRequest", "fields": {"status": "Approved"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "PR approved — {{record.title}}", "vi": "Yeu cau mua da duyet — {{record.title}}"}}, "position": {"x": 250, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "h1", "sourceHandle": "true"},
                    {"id": "e3", "source": "c1", "target": "h2", "sourceHandle": "false"},
                    {"id": "e4", "source": "h1", "target": "a1"},
                    {"id": "e5", "source": "h2", "target": "a1"},
                    {"id": "e6", "source": "a1", "target": "a2"},
                ]
            },
        },
        {
            "name": "Contract Expiry Alert",
            "description": "Contract updated → create renewal review task → notify procurement",
            "moduleName": "procurement",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "contract"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "contract"}, "position": {"x": 250, "y": 50}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Review: {{record.title}}", "vi": "Xem xet: {{record.title}}"}, "assignTo": "record_owner", "dueInDays": 14, "priority": "normal"}, "position": {"x": 250, "y": 200}},
                    {"id": "a2", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Contract updated: {{record.title}}", "vi": "Hop dong cap nhat: {{record.title}}"}}, "position": {"x": 250, "y": 350}},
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
            "description": "New campaign → parallel prep → approval → activate",
            "moduleName": "marketing",
            "triggerType": "recordCreated",
            "triggerConfig": {"objectName": "campaign"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordCreated", "data": {"objectName": "campaign"}, "position": {"x": 250, "y": 50}},
                    {"id": "p1", "type": "parallel", "data": {}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "createTask", "data": {"title": {"en": "Review content: {{record.name}}", "vi": "Xem xet noi dung: {{record.name}}"}, "assignTo": "creator", "dueInDays": 2, "priority": "high"}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createTask", "data": {"title": {"en": "Setup tracking: {{record.name}}", "vi": "Cai dat theo doi: {{record.name}}"}, "assignTo": "creator", "dueInDays": 3, "priority": "normal"}, "position": {"x": 400, "y": 350}},
                    {"id": "h1", "type": "approval", "data": {"approver": "manager", "timeoutHours": 24, "title": {"en": "Approve campaign: {{record.name}}", "vi": "Duyet chien dich: {{record.name}}"}}, "position": {"x": 250, "y": 500}},
                    {"id": "a3", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "campaign", "fields": {"status": "Active"}}, "position": {"x": 250, "y": 650}},
                    {"id": "a4", "type": "sendNotification", "data": {"target": "creator", "message": {"en": "Campaign live: {{record.name}}", "vi": "Chien dich bat dau: {{record.name}}"}}, "position": {"x": 250, "y": 800}},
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
            "name": "Lead Score → Qualify → Convert",
            "description": "Lead updated → if score >= 80 → qualify → create opportunity → notify sales",
            "moduleName": "marketing",
            "triggerType": "recordUpdated",
            "triggerConfig": {"objectName": "lead"},
            "definition": {
                "nodes": [
                    {"id": "t1", "type": "recordUpdated", "data": {"objectName": "lead"}, "position": {"x": 250, "y": 50}},
                    {"id": "c1", "type": "condition", "data": {"field": "score", "operator": "gte", "value": "80"}, "position": {"x": 250, "y": 200}},
                    {"id": "a1", "type": "updateRecord", "data": {"target": "trigger_record", "objectName": "lead", "fields": {"status": "QUALIFIED"}}, "position": {"x": 100, "y": 350}},
                    {"id": "a2", "type": "createRecord", "data": {"objectName": "opportunity", "fields": {"name": "Lead: {{record.name}}", "stage": "INCOMING"}}, "position": {"x": 100, "y": 500}},
                    {"id": "a3", "type": "sendNotification", "data": {"target": "record_owner", "message": {"en": "Lead qualified: {{record.name}} (score {{record.score}})", "vi": "Lead dat chuan: {{record.name}} (diem {{record.score}})"}}, "position": {"x": 100, "y": 650}},
                ],
                "edges": [
                    {"id": "e1", "source": "t1", "target": "c1"},
                    {"id": "e2", "source": "c1", "target": "a1", "sourceHandle": "true"},
                    {"id": "e3", "source": "a1", "target": "a2"},
                    {"id": "e4", "source": "a2", "target": "a3"},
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
                print(f"    + {wf['name']} (active)")
    print(f"    Total: {count} workflows")


if __name__ == "__main__":
    main()
