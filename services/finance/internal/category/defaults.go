package category

// Group names, the coarse level used to sort categories when correcting them by hand.
const (
	GroupPurchases  = "Achats et charges externes"
	GroupSales      = "Ventes et recettes"
	GroupStaff      = "Personnel et rémunérations"
	GroupTravel     = "Frais professionnels"
	GroupOperations = "Charges de gestion courante"
	GroupTaxes      = "Impôts, taxes et cotisations"
	GroupTreasury   = "Mouvements de trésorerie"
)

// Default is a system category with the keywords that suggest it (accent-free, lower case).
type Default struct {
	ID        string
	Group     string
	Name      string
	Direction string
	Keywords  []string
}

// Defaults is the system category list of a French association.
var Defaults = []Default{
	{"credit-bail-mobilier", GroupPurchases, "Crédit bail mobilier", Debit, []string{"credit bail", "leasing", "location longue duree"}},
	{"sous-traitance", GroupPurchases, "Sous-traitance", Debit, []string{"sous traitance", "sous-traitance", "prestataire"}},
	{"achat-marchandises", GroupPurchases, "Achat de marchandises", Debit, []string{"achat marchandise", "grossiste", "metro", "promocash"}},
	{"achat-matieres-premieres", GroupPurchases, "Achats de matières premières", Debit, []string{"matiere premiere", "bois", "leroy merlin", "castorama", "bricoman", "brico depot"}},
	{"achat-etudes-prestations", GroupPurchases, "Achat d'études et prestations de services", Debit, []string{"etude", "prestation", "consulting", "freelance", "malt"}},
	{"materiel-equipement-travaux", GroupPurchases, "Matériel d'équipement / travaux", Debit, []string{"travaux", "equipement", "machine", "imprimante 3d"}},
	{"petit-materiel", GroupPurchases, "Petit matériel / équipement", Debit, []string{"amazon", "ikea", "kiabi", "action", "gifi", "darty", "boulanger", "cdiscount", "lidl", "bureau vallee", "rs components", "farnell", "mouser", "aliexpress"}},
	{"publicite", GroupPurchases, "Publicité", Debit, []string{"google ads", "facebook ads", "meta ads", "vistaprint", "canva", "publicite", "flyer", "impression"}},
	{"cadeaux-clientele", GroupPurchases, "Cadeaux à la clientèle", Debit, []string{"cadeau", "goodies"}},
	{"frais-postaux-telecom", GroupPurchases, "Frais postaux et télécom.", Debit, []string{"orange", "sfr", "bouygues", "free mobile", "free sas", "la poste", "laposte", "colissimo", "chronopost", "mondial relay", "ovh telecom"}},
	{"frais-actes-contentieux", GroupPurchases, "Frais d'actes et de contentieux", Debit, []string{"huissier", "avocat", "notaire", "greffe", "tribunal", "infogreffe", "journal officiel"}},
	{"commission-sur-vente", GroupPurchases, "Commission sur vente (Malt, 5euros.com, ...)", Debit, []string{"commission vente", "helloasso commission", "sumup frais", "stripe fee", "paypal fee", "malt commission"}},
	{"frais-engages-clients", GroupPurchases, "Frais engagés pour vos clients", Debit, []string{"refacturation", "frais client"}},
	{"debours-clients", GroupPurchases, "Débours pour vos clients", Debit, []string{"debours"}},
	{"frais-divers", GroupPurchases, "Frais divers", Debit, nil},
	{"divers-pourboires-dons", GroupPurchases, "Divers (pourboires, dons courants)", Debit, []string{"pourboire", "don a"}},
	{"immobilisation", GroupPurchases, "Immobilisation", Debit, []string{"immobilisation"}},

	{"vente-marchandises", GroupSales, "Vente de marchandises (BIC)", Credit, []string{"vente marchandise", "sumup", "zettle", "lydia", "stripe", "buvette", "vente"}},
	{"vente-produits-fabriques", GroupSales, "Vente de produits fabriqués (BIC)", Credit, []string{"produit fabrique", "vente produit"}},
	{"prestations-bic", GroupSales, "Prestations de services artisanales ou commerciales (BIC)", Credit, []string{"prestation artisanale"}},
	{"prestations-bnc", GroupSales, "Prestations de services (BNC)", Credit, []string{"prestation", "facture", "reglement fac", "fac-", "devis"}},
	{"subvention-exploitation", GroupSales, "Subvention d'exploitation", Credit, []string{"subvention", "region ile de france", "ville de", "mairie", "caf ", "departement", "fdva", "crous", "cvec", "epita", "ademe"}},
	{"produits-financiers", GroupSales, "Recettes de produits financiers", Credit, []string{"interets", "interet livret", "produits financiers", "dividende"}},
	{"vente-immobilisation", GroupSales, "Vente d'une immobilisation", Credit, []string{"cession", "vente materiel"}},
	{"caution-recue", GroupSales, "Caution reçue", Credit, []string{"caution"}},
	{"cotisations-adherents", GroupSales, "Cotisations des adhérents", Credit, []string{"cotisation", "adhesion", "inscription membre", "helloasso adhesion"}},
	{"dons-mecenat", GroupSales, "Dons et mécénat", Credit, []string{"don ", "dons", "mecenat", "helloasso don", "leetchi", "ulule", "kisskiss"}},
	{"recettes-evenements", GroupSales, "Recettes d'événements et billetterie", Credit, []string{"billetterie", "billet", "evenement", "helloasso", "weezevent", "eventbrite", "yurplan"}},
	{"remboursement-assurance", GroupSales, "Remboursement d'assurance", Credit, []string{"remboursement sinistre", "indemnite assurance"}},
	{"autre-gain-divers", GroupSales, "Autre gain divers", Credit, nil},

	{"impots-source", GroupStaff, "Impôts à la source", Debit, []string{"prelevement a la source", "pas dgfip", "impot source"}},
	{"cotisation-retraite", GroupStaff, "Cotisation retraite", Debit, []string{"agirc", "arrco", "retraite", "malakoff", "ag2r", "cipav"}},
	{"cotisation-mutuelle", GroupStaff, "Cotisation mutuelle", Debit, []string{"mutuelle", "harmonie mutuelle", "alan", "swisslife sante"}},
	{"personnel-interimaire", GroupStaff, "Personnel intérimaire", Debit, []string{"interim", "adecco", "randstad", "manpower", "synergie"}},
	{"honoraires", GroupStaff, "Honoraires", Debit, []string{"honoraires", "expert comptable", "comptable", "commissaire aux comptes", "cabinet"}},
	{"remuneration", GroupStaff, "Rémunération", Debit, []string{"remuneration", "gratification", "indemnite stage"}},
	{"cotisation-urssaf", GroupStaff, "Cotisation à l'URSSAF", Debit, []string{"urssaf", "cotisations sociales"}},
	{"cotisations-organismes-sociaux", GroupStaff, "Cotisations aux autres organismes sociaux", Debit, []string{"organisme social", "msa", "carsat", "audiens", "afdas"}},
	{"cotisation-pole-emploi", GroupStaff, "Cotisation au Pôle Emploi", Debit, []string{"pole emploi", "france travail", "unedic"}},
	{"salaire-net", GroupStaff, "Salaire net", Debit, []string{"salaire", "paie ", "paye "}},
	{"autres-charges-personnel", GroupStaff, "Autres charges de personnel", Debit, []string{"medecine du travail", "tickets restaurant", "swile", "cheque dejeuner", "cesu"}},
	{"salaire-brut", GroupStaff, "Salaire brut", Debit, nil},

	{"formation-pro", GroupTravel, "Frais formation pro.", Debit, []string{"formation", "opco", "organisme de formation", "udemy", "openclassrooms"}},
	{"repas-hors-domicile", GroupTravel, "Repas hors domicile", Debit, []string{"restaurant", "resto", "boulangerie", "mcdonald", "mcdo", "burger", "sandwich", "kebab", "pizza", "uber eats", "deliveroo", "just eat", "cafe", "starbucks", "paul "}},
	{"location-materiel", GroupTravel, "Location de matériel", Debit, []string{"location materiel", "kiloutou", "loxam", "hertz", "europcar", "rent a car", "ada ", "getaround"}},
	{"frais-deplacement", GroupTravel, "Frais de déplacement", Debit, []string{"sncf", "ouigo", "flixbus", "blablacar", "uber", "bolt", "ratp", "navigo", "air france", "easyjet", "ryanair", "booking", "airbnb", "hotel", "ibis", "trainline", "peage", "vinci autoroutes", "sanef"}},
	{"repas-affaires", GroupTravel, "Repas d'affaires", Debit, []string{"repas d'affaires", "repas affaires", "repas partenaires"}},
	{"frais-reception", GroupTravel, "Frais de réception", Debit, []string{"reception", "traiteur", "buffet", "cocktail", "boissons", "carrefour", "auchan", "leclerc", "intermarche", "franprix", "monoprix", "picard", "grand frais"}},
	{"frais-vehicule-carburant", GroupTravel, "Frais véhicule et carburant", Debit, []string{"carburant", "totalenergies station", "esso", "shell", "bp station", "station service", "avia", "parking", "indigo", "norauto", "feu vert", "midas"}},

	{"assurance-pro", GroupOperations, "Assurance professionnelle", Debit, []string{"assurance", "maif", "macif", "maaf", "axa", "allianz", "hiscox", "groupama", "generali", "mma", "april"}},
	{"abonnement-logiciel", GroupOperations, "Abonnement logiciel", Debit, []string{"github", "google workspace", "gsuite", "microsoft", "adobe", "notion", "slack", "ovh", "scaleway", "aws", "gandi", "zoom", "dropbox", "figma", "jetbrains", "atlassian", "digitalocean", "hetzner", "cloudflare", "openai", "anthropic"}},
	{"entretien-reparations", GroupOperations, "Entretien et réparations", Debit, []string{"entretien", "reparation", "depannage", "plomberie", "serrurerie", "nettoyage", "menage"}},
	{"locations-immobilieres", GroupOperations, "Locations immobilières", Debit, []string{"loyer", "bail", "location salle", "foncia", "nexity", "citya", "charges locatives", "syndic"}},
	{"eau-electricite-gaz", GroupOperations, "Eau, électricité, gaz, ...", Debit, []string{"edf", "engie", "totalenergies", "veolia", "suez", "eau de paris", "enedis", "ekwateur", "ilek", "plenitude", "electricite", "gaz"}},
	{"frais-bancaires", GroupOperations, "Frais bancaires", Debit, []string{"frais bancaire", "frais tenue de compte", "tenue de compte", "cotis carte", "cotisation carte", "agios", "commission d'intervention", "frais de virement", "abonnement lcl", "lcl frais", "frais de tenue", "frais cb"}},
	{"autres-abonnements", GroupOperations, "Autres abonnements", Debit, []string{"abonnement", "netflix", "spotify", "canal", "adhesion federation", "cotisation federation"}},

	{"penalites-amendes", GroupTaxes, "Pénalités et amendes", Debit, []string{"amende", "antai", "majoration", "penalite", "pv ", "tresor public amende", "dgfip amende"}},
	{"cotisation-professionnelle", GroupTaxes, "Cotisation professionnelle", Debit, []string{"cotisation professionnelle", "chambre de commerce", "cci", "chambre des metiers", "cma", "cfe cotisation"}},
	{"remboursement-tva", GroupTaxes, "Remboursement de TVA", Credit, []string{"remboursement tva", "credit de tva", "dgfip remboursement"}},
	{"cotisation-sociale-urssaf", GroupTaxes, "Cotisation sociale Urssaf", Debit, []string{"urssaf", "cotisation sociale"}},
	{"tva-payee", GroupTaxes, "TVA Payée", Debit, []string{"tva", "dgfip tva", "impots tva", "sie tva"}},
	{"autres-impots", GroupTaxes, "Autres impôts", Debit, []string{"dgfip", "impot", "taxe", "tresor public", "dgfip taxe", "taxe fonciere", "taxe d'apprentissage"}},
	{"cfe", GroupTaxes, "CFE", Debit, []string{"cfe", "cotisation fonciere des entreprises"}},
	{"cotisation-facultative", GroupTaxes, "Cotisation facultative", Debit, []string{"cotisation facultative", "madelin"}},
	{"depense-personnelle", GroupTaxes, "Dépense personnelle", Debit, []string{"depense personnelle", "perso"}},
	{"cotisation-prevoyance", GroupTaxes, "Cotisation prévoyance", Debit, []string{"prevoyance", "malakoff humanis", "ag2r prevoyance"}},

	{"virement-interne", GroupTreasury, "Virement interne", Both, []string{"virement interne", "vir interne", "vir. interne", "vir compte a compte", "transfert interne", "wise", "livret"}},
	{"epargne", GroupTreasury, "Epargne", Both, []string{"epargne", "livret a", "livret asso", "compte sur livret", "placement"}},
	{"emprunt", GroupTreasury, "Emprunt", Both, []string{"emprunt", "echeance pret", "remboursement pret", "pret bancaire", "credit immobilier"}},
	{"apport-personnel", GroupTreasury, "Apport personnel", Credit, []string{"apport", "avance de tresorerie"}},
	{"associes-comptes-courants", GroupTreasury, "Associés - Comptes courants", Both, []string{"compte courant d'associe", "compte courant associe", "cca ", "avance membre"}},
	{"depot-caution", GroupTreasury, "Dépôt de caution", Debit, []string{"depot de garantie", "depot caution", "caution versee"}},
	{"capital-souscrit", GroupTreasury, "Capital souscrit, appelé, non versé", Credit, []string{"capital souscrit", "parts sociales", "capital social"}},
	{"remboursement-note-frais", GroupTreasury, "Remboursement de note de frais", Debit, []string{"note de frais", "remboursement frais", "ndf"}},
}
