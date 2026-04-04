# Navigation API Contract

**Endpoint**: `POST /metadata`
**Auth**: JWT required

## Queries

### navigationItems

Fetch all navigation items for the current workspace, ordered by display_order.

```graphql
query {
  navigationItems {
    id
    key
    labelKey
    icon
    route
    parentId
    displayOrder
    roleFilter
    sourceModule
    isActive
  }
}
```

**Response**: `data.navigationItems` — flat array, client builds tree from parentId.

### navigationItem

Fetch a single navigation item by ID.

```graphql
query($id: ID!) {
  navigationItem(id: $id) {
    id
    key
    labelKey
    icon
    route
    parentId
    displayOrder
    roleFilter
  }
}
```

## Mutations

### createNavigationItem

```graphql
mutation($input: CreateNavigationItemInput!) {
  createNavigationItem(input: $input) {
    id
    key
  }
}
```

**Input**:
```json
{
  "key": "custom.reports",
  "labelKey": "core.nav.reports",
  "icon": "M12 2L2 7l10...",
  "route": "/reports",
  "parentId": null,
  "displayOrder": 500,
  "roleFilter": "admin"
}
```

### updateNavigationItem

```graphql
mutation($id: ID!, $input: UpdateNavigationItemInput!) {
  updateNavigationItem(id: $id, input: $input) {
    id
    displayOrder
  }
}
```

### deleteNavigationItem

```graphql
mutation($id: ID!) {
  deleteNavigationItem(id: $id) {
    success
  }
}
```

### reorderNavigationItems

Batch update display_order for multiple items.

```graphql
mutation($items: [NavigationOrderInput!]!) {
  reorderNavigationItems(items: $items) {
    success
  }
}
```

**Input**:
```json
[
  { "id": "uuid-1", "displayOrder": 0 },
  { "id": "uuid-2", "displayOrder": 1 }
]
```
