"use client";

import { useEffect, useMemo, useState } from "react";
import { Archive, Boxes, Package2, Pencil, Plus, Search, Tag } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { Pagination } from "@/components/ui/pagination";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill, statusTone } from "@/components/ui/status-pill";
import { Field, Select } from "@/components/ui/field";
import { useWorkspace } from "@/components/workspace-provider";
import {
  useArchiveProduct,
  useCategories,
  useCreateCategory,
  useCreateProduct,
  useProducts,
  useUpdateProduct,
} from "@/hooks/use-products";
import { formatMoney, getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";
import type { Category, CreateProductPayload, Product, ProductStatus } from "@/types/product";

function canWrite(role?: MemberRole) {
  return role === "owner" || role === "admin" || role === "manager";
}

type ProductFormState = {
  name: string;
  sku: string;
  category_id: string;
  description: string;
  price_minor: string;
  cost_price_minor: string;
  track_inventory: boolean;
  low_stock_threshold: string;
  status: ProductStatus;
};

const emptyForm: ProductFormState = {
  name: "",
  sku: "",
  category_id: "",
  description: "",
  price_minor: "",
  cost_price_minor: "",
  track_inventory: true,
  low_stock_threshold: "5",
  status: "active",
};

function formFromProduct(p: Product): ProductFormState {
  return {
    name: p.name,
    sku: p.sku,
    category_id: p.category_id ? String(p.category_id) : "",
    description: p.description ?? "",
    price_minor: String(p.price_minor ?? 0),
    cost_price_minor: p.cost_price_minor != null ? String(p.cost_price_minor) : "",
    track_inventory: p.track_inventory,
    low_stock_threshold: String(p.low_stock_threshold ?? 0),
    status: p.status,
  };
}

export default function ProductsPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const role = activeTenant?.role as MemberRole | undefined;
  const writable = canWrite(role);

  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const [status, setStatus] = useState<"all" | ProductStatus>("all");
  const [categoryFilter, setCategoryFilter] = useState<string>("all");
  const limit = 10;

  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<Product | null>(null);
  const [form, setForm] = useState<ProductFormState>(emptyForm);

  const [showCategoryForm, setShowCategoryForm] = useState(false);
  const [categoryName, setCategoryName] = useState("");
  const [categoryDesc, setCategoryDesc] = useState("");

  useEffect(() => { setPage(1); }, [activeTenantId, status, categoryFilter, search]);
  useEffect(() => { setShowForm(false); setEditing(null); setForm(emptyForm); setShowCategoryForm(false); }, [activeTenantId]);

  const params = useMemo(() => ({
    page,
    limit,
    search: search || undefined,
    status: status === "all" ? undefined : status,
    category_id: categoryFilter !== "all" ? Number(categoryFilter) : undefined,
  }), [page, limit, search, status, categoryFilter]);

  const productsQuery = useProducts(activeTenant?.id, params, Boolean(activeTenant?.id));
  const categoriesQuery = useCategories(activeTenant?.id, { page: 1, limit: 100 }, Boolean(activeTenant?.id));
  const createProduct = useCreateProduct(activeTenant?.id ?? 0);
  const updateProduct = useUpdateProduct(activeTenant?.id ?? 0);
  const archiveProduct = useArchiveProduct(activeTenant?.id ?? 0);
  const createCategory = useCreateCategory(activeTenant?.id ?? 0);

  const categories: Category[] = categoriesQuery.data?.success ? categoriesQuery.data.data : [];
  const products = productsQuery.data?.success ? productsQuery.data.data : [];
  const total = productsQuery.data?.success ? productsQuery.data.meta.total : 0;
  const totalPages = Math.max(1, Math.ceil(total / limit));

  const openCreate = () => {
    setEditing(null);
    setForm(emptyForm);
    setShowForm(true);
  };
  const openEdit = (p: Product) => {
    setEditing(p);
    setForm(formFromProduct(p));
    setShowForm(true);
  };

  const onSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setSearch(searchInput.trim());
    setPage(1);
  };

  const submitProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeTenant?.id) return;
    const name = form.name.trim();
    const sku = form.sku.trim();
    if (name.length < 2) { toast.error("Product name is required."); return; }
    if (sku.length < 2) { toast.error("SKU is required."); return; }
    const price = Number(form.price_minor);
    if (!Number.isFinite(price) || price < 0) { toast.error("Price must be 0 or more."); return; }
    const cost = form.cost_price_minor.trim() === "" ? undefined : Number(form.cost_price_minor);
    if (cost !== undefined && (!Number.isFinite(cost) || cost < 0)) { toast.error("Cost price must be 0 or more."); return; }
    const low = Number(form.low_stock_threshold || "0");
    if (!Number.isFinite(low) || low < 0) { toast.error("Low stock threshold must be 0 or more."); return; }

    const payload: CreateProductPayload = {
      name,
      sku,
      category_id: form.category_id ? Number(form.category_id) : undefined,
      description: form.description.trim() || undefined,
      price_minor: Math.trunc(price),
      cost_price_minor: cost === undefined ? undefined : Math.trunc(cost),
      track_inventory: form.track_inventory,
      low_stock_threshold: Math.trunc(low),
    };

    try {
      if (editing) {
        const res = await updateProduct.mutateAsync({ productId: editing.id, payload: { ...payload, status: form.status } });
        if (res.success) toast.success(res.message || "Product updated.");
      } else {
        const res = await createProduct.mutateAsync(payload);
        if (res.success) toast.success(res.message || "Product created.");
      }
      setShowForm(false);
      setEditing(null);
      setForm(emptyForm);
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to save product."));
    }
  };

  const onArchive = async (p: Product) => {
    if (!confirm(`Archive "${p.name}"? It will be hidden from the default product list.`)) return;
    try {
      const res = await archiveProduct.mutateAsync(p.id);
      if (res.success) toast.success(res.message || "Product archived.");
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to archive product."));
    }
  };

  const submitCategory = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeTenant?.id) return;
    const name = categoryName.trim();
    if (name.length < 2) { toast.error("Category name is required."); return; }
    try {
      const res = await createCategory.mutateAsync({ name, description: categoryDesc.trim() || undefined });
      if (res.success) {
        toast.success(res.message || "Category created.");
        setCategoryName("");
        setCategoryDesc("");
        setShowCategoryForm(false);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to create category."));
    }
  };

  if (!activeTenant) return null;

  const currency = activeTenant.currency || "UGX";

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Catalog"
        title="Products"
        description={<>Manage products for <span className="font-medium text-foreground">{activeTenant.name}</span>.</>}
        action={writable ? (
          <>
            <Button type="button" variant="secondary" onClick={() => setShowCategoryForm((v) => !v)}>
              <Tag className="h-4 w-4" /> {showCategoryForm ? "Close category" : "Add category"}
            </Button>
            <Button type="button" onClick={openCreate}>
              <Plus className="h-4 w-4" /> Add product
            </Button>
          </>
        ) : undefined}
      />

      <div className="grid gap-4 md:grid-cols-3">
        <StatCard label="Products" value={productsQuery.data?.success ? productsQuery.data.meta.total : "—"} note="In this workspace" icon={Package2} tone="green" />
        <StatCard label="Categories" value={categoriesQuery.data?.success ? categoriesQuery.data.meta.total : "—"} note="Available for products" icon={Tag} tone="blue" />
        <StatCard label="Your access" value={roleLabel(activeTenant.role)} note={writable ? "You can manage products" : "Read-only access"} icon={Boxes} tone="slate" />
      </div>

      <Dialog open={showCategoryForm && writable} onOpenChange={setShowCategoryForm}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Add category</DialogTitle>
            <DialogDescription>Create a category to organize products in this workspace.</DialogDescription>
          </DialogHeader>
          <form onSubmit={submitCategory} className="space-y-4">
            <Field label="Name" htmlFor="catName">
              <Input id="catName" value={categoryName} onChange={(e) => setCategoryName(e.target.value)} placeholder="e.g. Beverages" />
            </Field>
            <Field label="Description (optional)" htmlFor="catDesc">
              <Input id="catDesc" value={categoryDesc} onChange={(e) => setCategoryDesc(e.target.value)} placeholder="Short description" />
            </Field>
            <DialogFooter>
              <Button type="button" variant="secondary" onClick={() => setShowCategoryForm(false)}>Cancel</Button>
              <Button type="submit" disabled={createCategory.isPending}>{createCategory.isPending ? "Saving..." : "Create category"}</Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog open={showForm && writable} onOpenChange={(open) => { setShowForm(open); if (!open) setEditing(null); }}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{editing ? "Edit product" : "Add product"}</DialogTitle>
            <DialogDescription>{editing ? "Update product details for this workspace." : "Create a new product for this workspace."}</DialogDescription>
          </DialogHeader>
          <form onSubmit={submitProduct} className="grid gap-4 md:grid-cols-2">
            <Field label="Product name" htmlFor="pName">
              <Input id="pName" value={form.name} onChange={(e) => setForm((s) => ({ ...s, name: e.target.value }))} placeholder="e.g. Arabica Coffee Beans" />
            </Field>
            <Field label="SKU" htmlFor="pSku">
              <Input id="pSku" value={form.sku} onChange={(e) => setForm((s) => ({ ...s, sku: e.target.value }))} placeholder="e.g. COF-001" />
            </Field>
            <Field label="Category" htmlFor="pCategory">
              <Select id="pCategory" value={form.category_id} onChange={(e) => setForm((s) => ({ ...s, category_id: e.target.value }))}>
                <option value="">No category</option>
                {categories.map((c) => <option key={c.id} value={String(c.id)}>{c.name}</option>)}
              </Select>
            </Field>
            <Field label="Status" htmlFor="pStatus" hint={!editing ? "New products are created as active." : undefined}>
              <Select id="pStatus" value={form.status} onChange={(e) => setForm((s) => ({ ...s, status: e.target.value as ProductStatus }))} disabled={!editing}>
                <option value="active">Active</option>
                <option value="draft">Draft</option>
                <option value="archived">Archived</option>
              </Select>
            </Field>
            <div className="md:col-span-2">
              <Field label="Description (optional)" htmlFor="pDesc">
                <Input id="pDesc" value={form.description} onChange={(e) => setForm((s) => ({ ...s, description: e.target.value }))} placeholder="Short product description" />
              </Field>
            </div>
            <Field label={`Price (${currency}, minor units)`} htmlFor="pPrice">
              <Input id="pPrice" type="number" min={0} value={form.price_minor} onChange={(e) => setForm((s) => ({ ...s, price_minor: e.target.value }))} placeholder="e.g. 25000" />
            </Field>
            <Field label="Cost price (optional)" htmlFor="pCost">
              <Input id="pCost" type="number" min={0} value={form.cost_price_minor} onChange={(e) => setForm((s) => ({ ...s, cost_price_minor: e.target.value }))} placeholder="e.g. 18000" />
            </Field>
            <Field label="Low stock threshold" htmlFor="pLow">
              <Input id="pLow" type="number" min={0} value={form.low_stock_threshold} onChange={(e) => setForm((s) => ({ ...s, low_stock_threshold: e.target.value }))} />
            </Field>
            <div className="flex items-end pb-2">
              <label className="inline-flex items-center gap-2 text-sm text-foreground">
                <input type="checkbox" checked={form.track_inventory} onChange={(e) => setForm((s) => ({ ...s, track_inventory: e.target.checked }))} className="h-4 w-4 rounded border-border text-primary focus:ring-primary/20" />
                Track inventory for this product
              </label>
            </div>
            <DialogFooter className="md:col-span-2 pt-1">
              <Button type="button" variant="secondary" onClick={() => { setShowForm(false); setEditing(null); }}>Cancel</Button>
              <Button type="submit" disabled={createProduct.isPending || updateProduct.isPending}>
                {createProduct.isPending || updateProduct.isPending ? "Saving..." : editing ? "Save changes" : "Create product"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Panel>
        <PanelHeader
          title="Product list"
          description="Search, filter, and manage your catalog."
          action={
            <form onSubmit={onSearchSubmit} className="flex flex-col gap-2 sm:flex-row sm:items-center">
              <div className="relative">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
                <Input value={searchInput} onChange={(e) => setSearchInput(e.target.value)} placeholder="Search name or SKU..." className="pl-9 sm:w-64" />
              </div>
              <Select value={status} onChange={(e) => setStatus(e.target.value as "all" | ProductStatus)} className="sm:w-[150px]">
                <option value="all">All statuses</option>
                <option value="active">Active</option>
                <option value="draft">Draft</option>
                <option value="archived">Archived</option>
              </Select>
              <Select value={categoryFilter} onChange={(e) => setCategoryFilter(e.target.value)} className="sm:w-[170px]">
                <option value="all">All categories</option>
                {categories.map((c) => <option key={c.id} value={String(c.id)}>{c.name}</option>)}
              </Select>
              <Button type="submit" variant="secondary">Search</Button>
            </form>
          }
        />

        <div className="overflow-x-auto">
          <table className="min-w-full text-left">
            <thead>
              <tr className="border-b border-border bg-[#fafbfc]">
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Product</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">SKU</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Category</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Price</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Status</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {productsQuery.isLoading ? (
                Array.from({ length: 6 }).map((_, i) => (
                  <tr key={i}><td colSpan={6} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-[#f3f5f7]" /></td></tr>
                ))
              ) : productsQuery.isError ? (
                <tr><td colSpan={6} className="px-5 py-8 text-sm text-[#8a4b4b] sm:px-6">{getErrorMessage(productsQuery.error, "Unable to load products.")}</td></tr>
              ) : products.length === 0 ? (
                <tr><td colSpan={6} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No products found.</td></tr>
              ) : (
                products.map((p) => {
                  const cat = categories.find((c) => c.id === p.category_id);
                  return (
                    <tr key={p.id} className="hover:bg-surface-alt/70">
                      <td className="px-5 py-4 sm:px-6">
                        <div>
                          <p className="text-sm font-medium text-foreground">{p.name}</p>
                          <p className="max-w-[360px] truncate text-xs text-muted">{p.description || "No description"}</p>
                        </div>
                      </td>
                      <td className="px-5 py-4 text-sm text-foreground sm:px-6 font-mono text-[12px]">{p.sku}</td>
                      <td className="px-5 py-4 text-sm text-muted sm:px-6">{cat?.name || (p.category_id ? `#${p.category_id}` : "—")}</td>
                      <td className="px-5 py-4 text-sm text-foreground sm:px-6">{formatMoney(p.price_minor, currency)}</td>
                      <td className="px-5 py-4 sm:px-6"><StatusPill value={p.status} tone={statusTone(p.status)} /></td>
                      <td className="px-5 py-4 text-right sm:px-6">
                        {writable ? (
                          <div className="inline-flex items-center gap-2">
                            <button type="button" onClick={() => openEdit(p)} className="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-white px-2.5 text-xs font-medium text-foreground hover:bg-surface-alt">
                              <Pencil className="h-3.5 w-3.5" /> Edit
                            </button>
                            {p.status !== "archived" && (
                              <button type="button" onClick={() => onArchive(p)} className="inline-flex h-8 items-center gap-1 rounded-lg border border-[#eadcdc] bg-white px-2.5 text-xs font-medium text-[#8a4b4b] hover:bg-[#fbf6f6]">
                                <Archive className="h-3.5 w-3.5" /> Archive
                              </button>
                            )}
                          </div>
                        ) : (
                          <span className="text-xs text-muted">�</span>
                        )}
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>

        <Pagination page={page} totalPages={totalPages} onChange={setPage} disabled={productsQuery.isLoading} />
      </Panel>
    </div>
  );
}
