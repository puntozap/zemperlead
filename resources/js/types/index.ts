export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export type Action = 'browse' | 'read' | 'edit' | 'add' | 'delete';

export const actionLabels: Record<Action, string> = {
    browse: 'Listar',
    read: 'Ver',
    edit: 'Editar',
    add: 'Crear',
    delete: 'Eliminar',
};

/** What the user's role allows, by resource. A missing resource means nothing. */
export type Permissions = Record<string, Action[]>;

export interface Role {
    id: number;
    name: string;
    slug: string;
}

export interface CompanyUser extends AuthUser {
    role_id: number | null;
}

export interface Resource {
    key: string;
    label: string;
}

export const menuIcons = [
    'home',
    'shield',
    'users',
    'folder',
    'list',
    'cog',
    'building',
    'document',
    'database',
] as const;

export type MenuIcon = (typeof menuIcons)[number];

/** An entry of the sidebar as the server filtered it: a link, or a group with children. */
export interface MenuNode {
    id: number;
    label: string;
    icon: MenuIcon;
    color: string;
    url?: string;
    children?: MenuNode[];
}

/** A menu item as the editor lists it, hidden ones included. */
export interface MenuItem {
    id: number;
    parent_id: number | null;
    label: string;
    icon: MenuIcon;
    color: string;
    url: string | null;
    resource: string | null;
    sort_order: number;
    active: boolean;
}

export interface Tenant {
    id: number;
    name: string;
    slug: string;
    active: boolean;
    /** How many columns the forms of its BREAD screens have: 1 or 2. */
    form_columns: number;
}

export interface Theme {
    accent: string;
    light: { panel: string; shell: string; border: string; text: string };
    dark: { background: string; card: string; shell: string; border: string; text: string };
}

export interface SharedProps {
    name: string;
    status: string | null;
    auth: { user: AuthUser | null; permissions: Permissions };
    menu: MenuNode[];
    /** True on the central site, false inside a company. */
    central: boolean;
    /** The company this page belongs to; null on the central site. */
    tenant: { name: string; slug: string; ai: boolean; form_columns: number } | null;
    /** The company's colors; the default palette on the central site. */
    theme: Theme;
    /** On the screen of a BREAD: where its summary is, and whether a period can be set. */
    panel?: { url: string; has_date: boolean } | null;
    [key: string]: unknown;
}

export type FieldType =
    | 'text'
    | 'textarea'
    | 'email'
    | 'number'
    | 'decimal'
    | 'boolean'
    | 'date'
    | 'datetime'
    | 'relation'
    | 'has_one'
    | 'has_many'
    | 'many_to_many';

/** The relations that are not a column of the table: they have a name of their own and read another table. */
export const relationKinds = ['has_one', 'has_many', 'many_to_many'] as const;

export function isRelationKind(type: FieldType): boolean {
    return (relationKinds as readonly string[]).includes(type);
}

export const fieldTypeLabels: Record<FieldType, string> = {
    text: 'Texto',
    textarea: 'Texto largo',
    email: 'Correo',
    number: 'Número entero',
    decimal: 'Decimal',
    boolean: 'Sí / No',
    date: 'Fecha',
    datetime: 'Fecha y hora',
    relation: 'Relación',
    has_one: 'Uno a uno',
    has_many: 'Uno a muchos',
    many_to_many: 'Muchos a muchos',
};

/** A BREAD as the screens of its table need it. */
export interface BreadMeta {
    id: number;
    table_name: string;
    slug: string;
    singular: string;
    plural: string;
    icon: MenuIcon;
    color: string;
    title_column: string | null;
}

export interface BreadFieldMeta {
    id: number;
    column_name: string;
    label: string;
    type: FieldType;
    in_browse: boolean;
    in_read: boolean;
    in_edit: boolean;
    in_add: boolean;
    required: boolean;
    relation_table: string | null;
    relation_label: string | null;
    relation_key: string | null;
    relation_pivot: string | null;
    relation_pivot_key: string | null;
}

/** A row of another table, as a relation lists it. */
export interface RelatedRow {
    id: number;
    label: string;
}

/** A row of a BREAD's table. A relation also carries the label of what it points at as "<column>__label". */
export type RecordRow = { id: number } & Record<string, string | number | boolean | RelatedRow[] | null>;

export interface Listing {
    rows: RecordRow[];
    total: number;
    page: number;
    per_page: number;
    last_page: number;
}

/** What the superadmin edits when building a BREAD. */
export type DefinitionField = {
    column: string;
    label: string;
    type: FieldType;
    browse: boolean;
    read: boolean;
    edit: boolean;
    add: boolean;
    required: boolean;
    relation_table: string;
    relation_label: string;
    relation_key: string;
    relation_pivot: string;
    relation_pivot_key: string;
};

export type Definition = {
    table: string;
    slug: string;
    singular: string;
    plural: string;
    icon: MenuIcon;
    color: string;
    title_column: string;
    sort_column: string;
    sort_desc: boolean;
    date_column: string;
    panel: { sum: string[] | null; group_by: string; filters: string[] | null };
    help: string;
    /** The registered model and controller the BREAD uses; empty is the generic ones. */
    model: string;
    controller: string;
    fields: DefinitionField[];
};

export interface DatabaseColumn {
    name: string;
    type: string;
    nullable: boolean;
}

export interface DatabaseTable {
    name: string;
    columns: DatabaseColumn[];
    rows: number;
    bread_id: number | null;
}

export interface TableStatus {
    name: string;
    eligible: boolean;
    reason: string;
    bread_id: number | null;
    slug: string | null;
}

export interface RelationTarget {
    name: string;
    eligible: boolean;
    /** The text columns that can name a row. */
    columns: string[];
    /** The integer columns that can point at another table. */
    keys: string[];
}
