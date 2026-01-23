use clap::Parser;
use serde::Serialize;
use std::collections::HashMap;
use std::fs;
use std::path::{Path, PathBuf};
use syn::visit::Visit;
use syn::{
    Fields, FnArg, GenericParam, Generics, ImplItem, Item, Pat, ReturnType, Type, Visibility,
};
use walkdir::WalkDir;

#[derive(Parser)]
#[command(name = "rustapi")]
#[command(about = "Extract Rust API surface as JSON")]
struct Cli {
    /// Directory containing Rust crates
    #[arg(long, default_value = ".")]
    dir: PathBuf,

    /// Output format: json or text
    #[arg(long, default_value = "json")]
    format: String,

    /// Filter to specific crate
    #[arg(long = "crate-filter")]
    crate_filter: Option<String>,

    /// Parse a single file (e.g., cargo expand output) instead of walking a directory
    #[arg(long)]
    file: Option<PathBuf>,

    /// Crate name to use when in --file mode
    #[arg(long = "crate-name")]
    crate_name: Option<String>,
}

#[derive(Debug, Serialize, Default)]
struct ApiReport {
    crates: Vec<CrateInfo>,
}

#[derive(Debug, Serialize, Default)]
struct CrateInfo {
    name: String,
    files: Vec<FileInfo>,
}

#[derive(Debug, Serialize, Default)]
struct FileInfo {
    path: String,
    items: Vec<ApiItem>,
}

#[derive(Debug, Serialize, Clone)]
struct ApiItem {
    kind: String,
    name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    visibility: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    generics: Vec<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    params: Vec<ParamInfo>,
    #[serde(skip_serializing_if = "Option::is_none")]
    return_type: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    fields: Vec<FieldInfo>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    variants: Vec<VariantInfo>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    methods: Vec<ApiItem>,
    #[serde(skip_serializing_if = "Option::is_none")]
    trait_name: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    self_type: Option<String>,
    line: usize,
}

#[derive(Debug, Serialize, Clone)]
struct ParamInfo {
    name: String,
    #[serde(rename = "type")]
    ty: String,
    #[serde(skip_serializing_if = "std::ops::Not::not")]
    mutable: bool,
    #[serde(skip_serializing_if = "std::ops::Not::not")]
    is_self: bool,
}

#[derive(Debug, Serialize, Clone)]
struct FieldInfo {
    name: String,
    #[serde(rename = "type")]
    ty: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    visibility: Option<String>,
}

#[derive(Debug, Serialize, Clone)]
struct VariantInfo {
    name: String,
    kind: String, // unit, tuple, struct
    #[serde(skip_serializing_if = "Vec::is_empty")]
    fields: Vec<FieldInfo>,
}

#[derive(Default)]
struct ApiVisitor {
    items: Vec<ApiItem>,
    current_impl_type: Option<String>,
    current_impl_trait: Option<String>,
    // File mode fields
    file_mode: bool,
    module_path: Vec<String>,
    file_items: HashMap<String, Vec<ApiItem>>,
    crate_name: String,
}

impl ApiVisitor {
    fn is_public(vis: &Visibility) -> bool {
        matches!(vis, Visibility::Public(_))
    }

    /// Check if an item has #[doc(hidden)] attribute
    fn is_doc_hidden(attrs: &[syn::Attribute]) -> bool {
        for attr in attrs {
            if attr.path().is_ident("doc") {
                if let syn::Meta::List(ref ml) = attr.meta {
                    let tokens = ml.tokens.to_string();
                    if tokens.trim() == "hidden" {
                        return true;
                    }
                }
            }
        }
        false
    }

    /// Get the virtual file path for the current module path
    fn current_file_path(&self) -> String {
        if self.module_path.is_empty() {
            format!("{}/src/lib.rs", self.crate_name)
        } else if self.module_path.len() == 1 {
            format!("{}/src/{}.rs", self.crate_name, self.module_path[0])
        } else {
            format!("{}/src/{}.rs", self.crate_name, self.module_path.join("/"))
        }
    }

    /// Push an item, routing to file_items in file mode
    fn push_item(&mut self, item: ApiItem) {
        if self.file_mode {
            let path = self.current_file_path();
            self.file_items.entry(path).or_default().push(item);
        } else {
            self.items.push(item);
        }
    }

    /// Extract #[path = "..."] attribute value from a module
    fn get_path_attr(attrs: &[syn::Attribute]) -> Option<String> {
        for attr in attrs {
            if attr.path().is_ident("path") {
                if let syn::Meta::NameValue(nv) = &attr.meta {
                    if let syn::Expr::Lit(expr_lit) = &nv.value {
                        if let syn::Lit::Str(s) = &expr_lit.lit {
                            return Some(s.value());
                        }
                    }
                }
            }
        }
        None
    }

    fn visibility_string(vis: &Visibility) -> Option<String> {
        match vis {
            Visibility::Public(_) => Some("pub".to_string()),
            Visibility::Restricted(r) => Some(format!("pub({})", quote::quote!(#r))),
            Visibility::Inherited => None,
        }
    }

    fn type_to_string(ty: &Type) -> String {
        quote::quote!(#ty).to_string().replace(" ", "")
    }

    fn generics_to_strings(generics: &Generics) -> Vec<String> {
        generics
            .params
            .iter()
            .map(|p| match p {
                GenericParam::Type(t) => t.ident.to_string(),
                GenericParam::Lifetime(l) => format!("'{}", l.lifetime.ident),
                GenericParam::Const(c) => format!("const {}", c.ident),
            })
            .collect()
    }

    fn return_type_to_string(ret: &ReturnType) -> Option<String> {
        match ret {
            ReturnType::Default => None,
            ReturnType::Type(_, ty) => Some(Self::type_to_string(ty)),
        }
    }

    fn extract_params(inputs: &syn::punctuated::Punctuated<FnArg, syn::token::Comma>) -> Vec<ParamInfo> {
        inputs
            .iter()
            .map(|arg| match arg {
                FnArg::Receiver(r) => ParamInfo {
                    name: "self".to_string(),
                    ty: if r.reference.is_some() {
                        if r.mutability.is_some() {
                            "&mut self".to_string()
                        } else {
                            "&self".to_string()
                        }
                    } else {
                        "self".to_string()
                    },
                    mutable: r.mutability.is_some(),
                    is_self: true,
                },
                FnArg::Typed(t) => {
                    let name = match t.pat.as_ref() {
                        Pat::Ident(i) => i.ident.to_string(),
                        _ => "_".to_string(),
                    };
                    ParamInfo {
                        name,
                        ty: Self::type_to_string(&t.ty),
                        mutable: false,
                        is_self: false,
                    }
                }
            })
            .collect()
    }
}

impl<'ast> Visit<'ast> for ApiVisitor {
    fn visit_item(&mut self, item: &'ast Item) {
        match item {
            Item::Mod(m) if self.file_mode => {
                // In file mode, track module nesting to reconstruct file paths
                if let Some(ref content) = m.content {
                    // Skip doc(hidden) modules
                    if Self::is_doc_hidden(&m.attrs) {
                        return;
                    }

                    // Determine module name: check for #[path = "..."] override
                    let mod_name = if let Some(path_val) = Self::get_path_attr(&m.attrs) {
                        // #[path = "plugin.rs"] mod plugin_ -> use "plugin"
                        path_val.trim_end_matches(".rs").to_string()
                    } else {
                        m.ident.to_string()
                    };

                    self.module_path.push(mod_name);
                    for item in &content.1 {
                        self.visit_item(item);
                    }
                    self.module_path.pop();
                }
                // Don't call visit_item recursively via syn::visit (we handled it)
                return;
            }

            Item::Fn(f) if Self::is_public(&f.vis) => {
                if Self::is_doc_hidden(&f.attrs) {
                    return;
                }
                self.push_item(ApiItem {
                    kind: "fn".to_string(),
                    name: f.sig.ident.to_string(),
                    visibility: Self::visibility_string(&f.vis),
                    generics: Self::generics_to_strings(&f.sig.generics),
                    params: Self::extract_params(&f.sig.inputs),
                    return_type: Self::return_type_to_string(&f.sig.output),
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Struct(s) if Self::is_public(&s.vis) => {
                if Self::is_doc_hidden(&s.attrs) {
                    return;
                }
                let fields = match &s.fields {
                    Fields::Named(named) => named
                        .named
                        .iter()
                        .map(|f| FieldInfo {
                            name: f.ident.as_ref().map(|i| i.to_string()).unwrap_or_default(),
                            ty: Self::type_to_string(&f.ty),
                            visibility: Self::visibility_string(&f.vis),
                        })
                        .collect(),
                    Fields::Unnamed(unnamed) => unnamed
                        .unnamed
                        .iter()
                        .enumerate()
                        .map(|(i, f)| FieldInfo {
                            name: i.to_string(),
                            ty: Self::type_to_string(&f.ty),
                            visibility: Self::visibility_string(&f.vis),
                        })
                        .collect(),
                    Fields::Unit => vec![],
                };
                self.push_item(ApiItem {
                    kind: "struct".to_string(),
                    name: s.ident.to_string(),
                    visibility: Self::visibility_string(&s.vis),
                    generics: Self::generics_to_strings(&s.generics),
                    fields,
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Enum(e) if Self::is_public(&e.vis) => {
                if Self::is_doc_hidden(&e.attrs) {
                    return;
                }
                let variants = e
                    .variants
                    .iter()
                    .map(|v| {
                        let (kind, fields) = match &v.fields {
                            Fields::Unit => ("unit".to_string(), vec![]),
                            Fields::Unnamed(u) => (
                                "tuple".to_string(),
                                u.unnamed
                                    .iter()
                                    .enumerate()
                                    .map(|(i, f)| FieldInfo {
                                        name: i.to_string(),
                                        ty: Self::type_to_string(&f.ty),
                                        visibility: None,
                                    })
                                    .collect(),
                            ),
                            Fields::Named(n) => (
                                "struct".to_string(),
                                n.named
                                    .iter()
                                    .map(|f| FieldInfo {
                                        name: f.ident.as_ref().map(|i| i.to_string()).unwrap_or_default(),
                                        ty: Self::type_to_string(&f.ty),
                                        visibility: Self::visibility_string(&f.vis),
                                    })
                                    .collect(),
                            ),
                        };
                        VariantInfo {
                            name: v.ident.to_string(),
                            kind,
                            fields,
                        }
                    })
                    .collect();
                self.push_item(ApiItem {
                    kind: "enum".to_string(),
                    name: e.ident.to_string(),
                    visibility: Self::visibility_string(&e.vis),
                    generics: Self::generics_to_strings(&e.generics),
                    variants,
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Trait(t) if Self::is_public(&t.vis) => {
                if Self::is_doc_hidden(&t.attrs) {
                    return;
                }
                let methods: Vec<ApiItem> = t
                    .items
                    .iter()
                    .filter_map(|item| {
                        if let syn::TraitItem::Fn(m) = item {
                            Some(ApiItem {
                                kind: "fn".to_string(),
                                name: m.sig.ident.to_string(),
                                visibility: Some("pub".to_string()),
                                generics: Self::generics_to_strings(&m.sig.generics),
                                params: Self::extract_params(&m.sig.inputs),
                                return_type: Self::return_type_to_string(&m.sig.output),
                                line: 0,
                                ..Default::default()
                            })
                        } else {
                            None
                        }
                    })
                    .collect();
                self.push_item(ApiItem {
                    kind: "trait".to_string(),
                    name: t.ident.to_string(),
                    visibility: Self::visibility_string(&t.vis),
                    generics: Self::generics_to_strings(&t.generics),
                    methods,
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Type(t) if Self::is_public(&t.vis) => {
                if Self::is_doc_hidden(&t.attrs) {
                    return;
                }
                self.push_item(ApiItem {
                    kind: "type".to_string(),
                    name: t.ident.to_string(),
                    visibility: Self::visibility_string(&t.vis),
                    generics: Self::generics_to_strings(&t.generics),
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Const(c) if Self::is_public(&c.vis) => {
                if Self::is_doc_hidden(&c.attrs) {
                    return;
                }
                self.push_item(ApiItem {
                    kind: "const".to_string(),
                    name: c.ident.to_string(),
                    visibility: Self::visibility_string(&c.vis),
                    return_type: Some(Self::type_to_string(&c.ty)),
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Static(s) if Self::is_public(&s.vis) => {
                if Self::is_doc_hidden(&s.attrs) {
                    return;
                }
                self.push_item(ApiItem {
                    kind: "static".to_string(),
                    name: s.ident.to_string(),
                    visibility: Self::visibility_string(&s.vis),
                    return_type: Some(Self::type_to_string(&s.ty)),
                    line: 0,
                    ..Default::default()
                });
            }

            Item::Impl(imp) => {
                // Extract the self type
                let self_type = Self::type_to_string(&imp.self_ty);
                let trait_name = imp.trait_.as_ref().map(|(_, path, _)| {
                    quote::quote!(#path).to_string()
                });

                let methods: Vec<ApiItem> = imp
                    .items
                    .iter()
                    .filter_map(|item| {
                        if let ImplItem::Fn(m) = item {
                            // Skip doc(hidden) methods
                            if Self::is_doc_hidden(&m.attrs) {
                                return None;
                            }
                            if Self::is_public(&m.vis) || trait_name.is_some() {
                                return Some(ApiItem {
                                    kind: "fn".to_string(),
                                    name: m.sig.ident.to_string(),
                                    visibility: Self::visibility_string(&m.vis),
                                    generics: Self::generics_to_strings(&m.sig.generics),
                                    params: Self::extract_params(&m.sig.inputs),
                                    return_type: Self::return_type_to_string(&m.sig.output),
                                    line: 0,
                                    ..Default::default()
                                });
                            }
                        }
                        None
                    })
                    .collect();

                if !methods.is_empty() {
                    self.push_item(ApiItem {
                        kind: "impl".to_string(),
                        name: self_type.clone(),
                        self_type: Some(self_type),
                        trait_name,
                        generics: Self::generics_to_strings(&imp.generics),
                        methods,
                        line: 0,
                        ..Default::default()
                    });
                }
            }

            _ => {}
        }
        syn::visit::visit_item(self, item);
    }
}

impl Default for ApiItem {
    fn default() -> Self {
        Self {
            kind: String::new(),
            name: String::new(),
            visibility: None,
            generics: vec![],
            params: vec![],
            return_type: None,
            fields: vec![],
            variants: vec![],
            methods: vec![],
            trait_name: None,
            self_type: None,
            line: 0,
        }
    }
}

fn parse_file(path: &Path) -> Result<Vec<ApiItem>, Box<dyn std::error::Error>> {
    let content = fs::read_to_string(path)?;
    let file = syn::parse_file(&content)?;

    let mut visitor = ApiVisitor::default();
    visitor.visit_file(&file);

    Ok(visitor.items)
}

fn find_crates(dir: &Path) -> HashMap<String, PathBuf> {
    let mut crates = HashMap::new();

    for entry in WalkDir::new(dir).max_depth(2) {
        let entry = match entry {
            Ok(e) => e,
            Err(_) => continue,
        };

        if entry.file_name() == "Cargo.toml" {
            let cargo_path = entry.path();
            if let Ok(content) = fs::read_to_string(cargo_path) {
                // Simple parsing to get crate name
                for line in content.lines() {
                    if line.starts_with("name") {
                        if let Some(name) = line.split('"').nth(1) {
                            crates.insert(name.to_string(), cargo_path.parent().unwrap().to_path_buf());
                        }
                        break;
                    }
                }
            }
        }
    }

    crates
}

fn process_crate(name: &str, crate_dir: &Path, base_dir: &Path) -> CrateInfo {
    let src_dir = crate_dir.join("src");
    let mut files = vec![];

    for entry in WalkDir::new(&src_dir) {
        let entry = match entry {
            Ok(e) => e,
            Err(_) => continue,
        };

        if entry.path().extension().map(|e| e == "rs").unwrap_or(false) {
            let rel_path = entry.path().strip_prefix(base_dir).unwrap_or(entry.path());

            match parse_file(entry.path()) {
                Ok(items) if !items.is_empty() => {
                    files.push(FileInfo {
                        path: rel_path.to_string_lossy().to_string(),
                        items,
                    });
                }
                Ok(_) => {}
                Err(e) => {
                    eprintln!("Warning: Failed to parse {}: {}", entry.path().display(), e);
                }
            }
        }
    }

    CrateInfo {
        name: name.to_string(),
        files,
    }
}

fn process_file_mode(file_path: &Path, crate_name: &str) -> ApiReport {
    let content = match fs::read_to_string(file_path) {
        Ok(c) => c,
        Err(e) => {
            eprintln!("Error reading {}: {}", file_path.display(), e);
            std::process::exit(1);
        }
    };

    let file = match syn::parse_file(&content) {
        Ok(f) => f,
        Err(e) => {
            eprintln!("Error parsing {}: {}", file_path.display(), e);
            std::process::exit(1);
        }
    };

    let mut visitor = ApiVisitor {
        file_mode: true,
        crate_name: crate_name.to_string(),
        ..Default::default()
    };
    visitor.visit_file(&file);

    // Build CrateInfo from file_items
    let mut files: Vec<FileInfo> = visitor
        .file_items
        .into_iter()
        .filter(|(_, items)| !items.is_empty())
        .map(|(path, items)| FileInfo { path, items })
        .collect();
    files.sort_by(|a, b| a.path.cmp(&b.path));

    ApiReport {
        crates: vec![CrateInfo {
            name: crate_name.to_string(),
            files,
        }],
    }
}

fn main() {
    let cli = Cli::parse();

    let report = if let Some(ref file_path) = cli.file {
        let crate_name = cli
            .crate_name
            .as_deref()
            .unwrap_or_else(|| {
                eprintln!("--crate-name is required when using --file");
                std::process::exit(1);
            });
        process_file_mode(file_path, crate_name)
    } else {
        let crates = find_crates(&cli.dir);
        let mut report = ApiReport::default();

        for (name, crate_dir) in &crates {
            if let Some(ref filter) = cli.crate_filter {
                if name != filter {
                    continue;
                }
            }

            let crate_info = process_crate(name, crate_dir, &cli.dir);
            if !crate_info.files.is_empty() {
                report.crates.push(crate_info);
            }
        }

        // Sort for consistent output
        report.crates.sort_by(|a, b| a.name.cmp(&b.name));
        for crate_info in &mut report.crates {
            crate_info.files.sort_by(|a, b| a.path.cmp(&b.path));
        }

        report
    };

    match cli.format.as_str() {
        "json" => {
            println!("{}", serde_json::to_string_pretty(&report).unwrap());
        }
        _ => {
            for crate_info in &report.crates {
                println!("Crate: {}", crate_info.name);
                for file in &crate_info.files {
                    println!("  File: {}", file.path);
                    for item in &file.items {
                        println!("    {} {}", item.kind, item.name);
                    }
                }
            }
        }
    }
}
