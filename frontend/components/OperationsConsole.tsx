"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import { apiFetch, errorLines } from "@/lib/client";
import type {
  CompanyCrop,
  CompanyLocation,
  CompanySector,
  CropCatalogItem,
  LocationType,
  Sector,
} from "@/types/api";

const LOCATION_TYPE_LABELS: Record<LocationType, string> = {
  FACTORY: "Factory",
  COLLECTION_CENTER: "Collection center",
  HEADQUARTERS: "Headquarters",
  OTHER: "Other",
};

const LOCATION_TYPES: LocationType[] = ["COLLECTION_CENTER", "FACTORY", "HEADQUARTERS", "OTHER"];

interface Feedback {
  tone: "success" | "error";
  title?: string;
  lines: string[];
}

export default function OperationsConsole() {
  const [sectors, setSectors] = useState<Sector[]>([]);
  const [cropCatalog, setCropCatalog] = useState<CropCatalogItem[]>([]);
  const [companySectors, setCompanySectors] = useState<CompanySector[]>([]);
  const [companyCrops, setCompanyCrops] = useState<CompanyCrop[]>([]);
  const [locations, setLocations] = useState<CompanyLocation[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  const [editingLocationId, setEditingLocationId] = useState<string | null>(null);
  const [locCode, setLocCode] = useState("");
  const [locName, setLocName] = useState("");
  const [locType, setLocType] = useState<LocationType>("COLLECTION_CENTER");
  const [locParentId, setLocParentId] = useState("");
  const [locCounty, setLocCounty] = useState("");
  const [locAddress, setLocAddress] = useState("");
  const [locErrors, setLocErrors] = useState<string[]>([]);
  const [locSaving, setLocSaving] = useState(false);

  const [cropCatalogId, setCropCatalogId] = useState("");
  const [cropLocalName, setCropLocalName] = useState("");
  const [cropUnit, setCropUnit] = useState("");
  const [cropErrors, setCropErrors] = useState<string[]>([]);
  const [cropSaving, setCropSaving] = useState(false);

  const loadAll = useCallback(async () => {
    setLoadError(null);
    const [sectorsRes, catalogRes, csRes, ccRes, locRes] = await Promise.all([
      apiFetch<Sector[]>("/api/sectors"),
      apiFetch<CropCatalogItem[]>("/api/crops"),
      apiFetch<CompanySector[]>("/api/company/sectors"),
      apiFetch<CompanyCrop[]>("/api/company/crops"),
      apiFetch<CompanyLocation[]>("/api/company/locations"),
    ]);
    const failed = [sectorsRes, catalogRes, csRes, ccRes, locRes].find((res) => !res.success);
    if (failed) {
      setLoadError(failed.message ?? "Could not load company setup.");
    }
    setSectors(sectorsRes.data ?? []);
    setCropCatalog(catalogRes.data ?? []);
    setCompanySectors(csRes.data ?? []);
    setCompanyCrops(ccRes.data ?? []);
    setLocations(locRes.data ?? []);
    setLoading(false);
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  function resetLocationForm() {
    setEditingLocationId(null);
    setLocCode("");
    setLocName("");
    setLocType("COLLECTION_CENTER");
    setLocParentId("");
    setLocCounty("");
    setLocAddress("");
    setLocErrors([]);
  }

  async function enableSector(sector: Sector) {
    setBusyId(`sector:${sector.id}`);
    setFeedback(null);
    const res = await apiFetch<Sector>("/api/company/sectors", {
      method: "POST",
      body: { sector_id: sector.id },
    });
    setBusyId(null);
    if (!res.success) {
      setFeedback({
        tone: "error",
        title: "Sector was not enabled.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setFeedback({ tone: "success", lines: [`${sector.name} sector enabled. You can now configure its crops.`] });
    void loadAll();
  }

  async function configureCrop(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setCropErrors([]);
    setFeedback(null);
    if (!cropCatalogId) {
      setCropErrors(["Select a crop to configure."]);
      return;
    }
    setCropSaving(true);
    const res = await apiFetch<CompanyCrop>("/api/company/crops", {
      method: "POST",
      body: { crop_id: cropCatalogId, local_name: cropLocalName.trim(), unit_of_measure: cropUnit.trim() },
    });
    setCropSaving(false);
    if (!res.success || !res.data) {
      setCropErrors(errorLines(res.message ?? "Crop was not configured.", res.error?.details));
      return;
    }
    setFeedback({
      tone: "success",
      lines: [`Crop ${res.data.display_name} configured with unit ${res.data.unit_of_measure}.`],
    });
    setCropCatalogId("");
    setCropLocalName("");
    setCropUnit("");
    void loadAll();
  }

  function startEditLocation(location: CompanyLocation) {
    setEditingLocationId(location.id);
    setLocCode(location.code);
    setLocName(location.name);
    setLocType(location.location_type);
    setLocParentId(location.parent_id ?? "");
    setLocCounty(location.county ?? "");
    setLocAddress(location.address ?? "");
    setLocErrors([]);
    setFeedback(null);
  }

  async function saveLocation(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLocErrors([]);
    setFeedback(null);
    const local: string[] = [];
    if (!locCode.trim()) local.push("Location code is required.");
    if (!locName.trim()) local.push("Location name is required.");
    if (local.length > 0) {
      setLocErrors(local);
      return;
    }
    setLocSaving(true);
    const body = {
      code: locCode.trim(),
      name: locName.trim(),
      location_type: locType,
      parent_id: locParentId,
      county: locCounty.trim(),
      address: locAddress.trim(),
    };
    const res = editingLocationId
      ? await apiFetch<CompanyLocation>(`/api/company/locations/${encodeURIComponent(editingLocationId)}`, {
          method: "PATCH",
          body,
        })
      : await apiFetch<CompanyLocation>("/api/company/locations", { method: "POST", body });
    setLocSaving(false);
    if (!res.success || !res.data) {
      setLocErrors(errorLines(res.message ?? "Location was not saved.", res.error?.details));
      return;
    }
    setFeedback({
      tone: "success",
      lines: [editingLocationId ? `Location ${res.data.name} updated.` : `Location ${res.data.name} created.`],
    });
    resetLocationForm();
    void loadAll();
  }

  async function deactivateLocation(location: CompanyLocation) {
    if (!window.confirm(`Deactivate ${location.name}? New deliveries cannot use it after this.`)) {
      return;
    }
    setBusyId(`location:${location.id}`);
    setFeedback(null);
    const res = await apiFetch<CompanyLocation>(
      `/api/company/locations/${encodeURIComponent(location.id)}/deactivate`,
      { method: "POST" },
    );
    setBusyId(null);
    if (!res.success || !res.data) {
      setFeedback({
        tone: "error",
        title: "Location was not deactivated.",
        lines: errorLines(res.message, res.error?.details),
      });
      return;
    }
    setFeedback({ tone: "success", lines: [`Location ${res.data.name} deactivated.`] });
    void loadAll();
  }

  const enabledSectorCodes = new Set(companySectors.map((item) => item.code));
  const availableCrops = cropCatalog.filter(
    (item) => item.enabled === false && !companyCrops.some((crop) => crop.crop_id === item.id || crop.code === item.code),
  );
  const parentOptions = locations.filter((item) => item.is_active && item.id !== editingLocationId);

  if (loading) {
    return (
      <section className="card">
        <div className="loading-block">Loading company setup…</div>
      </section>
    );
  }

  return (
    <>
      {loadError ? (
        <div className="alert alert-error" role="alert">
          <strong>Could not load company setup.</strong>
          <span>{loadError}</span>
        </div>
      ) : null}
      {feedback ? (
        <div
          className={`alert ${feedback.tone === "error" ? "alert-error" : "alert-success"}`}
          role={feedback.tone === "error" ? "alert" : "status"}
        >
          {feedback.title ? <strong>{feedback.title}</strong> : null}
          <ul>
            {feedback.lines.map((line, index) => (
              <li key={index}>{line}</li>
            ))}
          </ul>
        </div>
      ) : null}

      <section className="card" aria-labelledby="locations-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="locations-title">
              Locations
            </h2>
            <p className="card-desc">
              Factories, collection centers and other operating locations for this company. Delivery records
              must use an active location. Each company sees only its own locations.
            </p>
          </div>
        </div>

        {locations.length === 0 ? (
          <div className="empty-state">
            <strong>No locations yet</strong>
            Add a factory or collection center below.
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th scope="col">Code</th>
                  <th scope="col">Name</th>
                  <th scope="col">Type</th>
                  <th scope="col">Parent</th>
                  <th scope="col">County</th>
                  <th scope="col">Status</th>
                  <th scope="col">Action</th>
                </tr>
              </thead>
              <tbody>
                {locations.map((location) => {
                  const parent = locations.find((item) => item.id === location.parent_id);
                  return (
                    <tr key={location.id}>
                      <td className="mono">{location.code}</td>
                      <td>
                        <strong>{location.name}</strong>
                        {location.address ? <div className="cell-muted">{location.address}</div> : null}
                      </td>
                      <td>{LOCATION_TYPE_LABELS[location.location_type]}</td>
                      <td>{parent ? parent.name : "—"}</td>
                      <td>{location.county ?? "—"}</td>
                      <td>
                        <span className={`badge ${location.is_active ? "badge-active" : "badge-inactive"}`}>
                          {location.is_active ? "Active" : "Inactive"}
                        </span>
                      </td>
                      <td className="cell-nowrap">
                        {location.is_active ? (
                          <div className="row-actions">
                            <button
                              type="button"
                              className="btn btn-secondary btn-sm"
                              onClick={() => startEditLocation(location)}
                              disabled={busyId !== null || locSaving}
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              className="btn btn-danger-ghost btn-sm"
                              onClick={() => void deactivateLocation(location)}
                              disabled={busyId !== null || locSaving}
                            >
                              {busyId === `location:${location.id}` ? "Saving…" : "Deactivate"}
                            </button>
                          </div>
                        ) : (
                          <span className="cell-muted">—</span>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}

        <div className="create-box">
          <h3>{editingLocationId ? "Edit location" : "Add location"}</h3>
          {locErrors.length > 0 ? (
            <div className="alert alert-error" role="alert">
              <strong>Location was not saved.</strong>
              <ul>
                {locErrors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          ) : null}
          <form onSubmit={saveLocation} noValidate>
            <div className="farmers-form-grid">
              <div className="field">
                <label htmlFor="loc-code">Code</label>
                <input
                  id="loc-code"
                  type="text"
                  value={locCode}
                  onChange={(event) => setLocCode(event.target.value)}
                  placeholder="FAC-1"
                  autoComplete="off"
                  required
                  disabled={locSaving}
                />
              </div>
              <div className="field">
                <label htmlFor="loc-name">Name</label>
                <input
                  id="loc-name"
                  type="text"
                  value={locName}
                  onChange={(event) => setLocName(event.target.value)}
                  placeholder="Factory A"
                  autoComplete="off"
                  required
                  disabled={locSaving}
                />
              </div>
              <div className="field">
                <label htmlFor="loc-type">Type</label>
                <select
                  id="loc-type"
                  value={locType}
                  onChange={(event) => setLocType(event.target.value as LocationType)}
                  disabled={locSaving}
                >
                  {LOCATION_TYPES.map((type) => (
                    <option key={type} value={type}>
                      {LOCATION_TYPE_LABELS[type]}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label htmlFor="loc-parent">Parent location</label>
                <select
                  id="loc-parent"
                  value={locParentId}
                  onChange={(event) => setLocParentId(event.target.value)}
                  disabled={locSaving}
                >
                  <option value="">None (top level)</option>
                  {parentOptions.map((item) => (
                    <option key={item.id} value={item.id}>
                      {item.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label htmlFor="loc-county">County or region</label>
                <input
                  id="loc-county"
                  type="text"
                  value={locCounty}
                  onChange={(event) => setLocCounty(event.target.value)}
                  placeholder="Optional"
                  autoComplete="off"
                  disabled={locSaving}
                />
              </div>
              <div className="field">
                <label htmlFor="loc-address">Address</label>
                <input
                  id="loc-address"
                  type="text"
                  value={locAddress}
                  onChange={(event) => setLocAddress(event.target.value)}
                  placeholder="Optional"
                  autoComplete="off"
                  disabled={locSaving}
                />
              </div>
            </div>
            <div className="create-footer">
              {editingLocationId ? (
                <button type="button" className="btn btn-secondary" onClick={resetLocationForm} disabled={locSaving}>
                  Cancel
                </button>
              ) : null}
              <button type="submit" className="btn btn-primary" disabled={locSaving}>
                {locSaving ? "Saving…" : editingLocationId ? "Save location" : "Add location"}
              </button>
            </div>
          </form>
        </div>
      </section>

      <section className="card" aria-labelledby="sectors-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="sectors-title">
              Sectors
            </h2>
            <p className="card-desc">
              Enable the agricultural sectors your company works in. Enable a sector before configuring its
              crops. Only a company administrator can change setup.
            </p>
          </div>
        </div>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th scope="col">Sector</th>
                <th scope="col">Code</th>
                <th scope="col">Status</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {sectors.map((sector) => {
                const enabled = sector.enabled || enabledSectorCodes.has(sector.code);
                return (
                  <tr key={sector.id}>
                    <td>
                      <strong>{sector.name}</strong>
                    </td>
                    <td className="mono">{sector.code}</td>
                    <td>
                      <span className={`badge ${enabled ? "badge-active" : "badge-inactive"}`}>
                        {enabled ? "Enabled" : "Not enabled"}
                      </span>
                    </td>
                    <td className="cell-nowrap">
                      {enabled ? (
                        <span className="cell-muted">—</span>
                      ) : (
                        <button
                          type="button"
                          className="btn btn-secondary btn-sm"
                          onClick={() => void enableSector(sector)}
                          disabled={busyId !== null}
                        >
                          {busyId === `sector:${sector.id}` ? "Enabling…" : "Enable sector"}
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>

      <section className="card" aria-labelledby="crops-title">
        <div className="card-head">
          <div>
            <h2 className="card-title" id="crops-title">
              Crops
            </h2>
            <p className="card-desc">
              Crops this company receives. Deliveries can use only active company crops. A crop can be
              configured after its sector is enabled.
            </p>
          </div>
        </div>
        {companyCrops.length === 0 ? (
          <div className="empty-state">
            <strong>No crops configured yet</strong>
            Enable a sector, then configure a crop below.
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th scope="col">Crop</th>
                  <th scope="col">Code</th>
                  <th scope="col">Sector</th>
                  <th scope="col">Unit</th>
                  <th scope="col">Status</th>
                </tr>
              </thead>
              <tbody>
                {companyCrops.map((crop) => (
                  <tr key={crop.id}>
                    <td>
                      <strong>{crop.display_name}</strong>
                      {crop.local_name ? <div className="cell-muted">Catalog: {crop.name}</div> : null}
                    </td>
                    <td className="mono">{crop.code}</td>
                    <td>{crop.sector_code}</td>
                    <td>{crop.unit_of_measure}</td>
                    <td>
                      <span className={`badge ${crop.is_active ? "badge-active" : "badge-inactive"}`}>
                        {crop.is_active ? "Active" : "Inactive"}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <div className="create-box">
          <h3>Configure crop</h3>
          {cropErrors.length > 0 ? (
            <div className="alert alert-error" role="alert">
              <strong>Crop was not configured.</strong>
              <ul>
                {cropErrors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          ) : null}
          {availableCrops.length === 0 ? (
            <p className="card-desc">All supported crops are already configured for this company.</p>
          ) : (
            <form onSubmit={configureCrop} noValidate>
              <div className="farmers-form-grid">
                <div className="field">
                  <label htmlFor="crop-catalog">Supported crop</label>
                  <select
                    id="crop-catalog"
                    value={cropCatalogId}
                    onChange={(event) => setCropCatalogId(event.target.value)}
                    disabled={cropSaving}
                    required
                  >
                    <option value="">Select a crop</option>
                    {availableCrops.map((item) => (
                      <option key={item.id} value={item.id}>
                        {item.name} ({item.sector_name})
                      </option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="crop-local-name">Local name</label>
                  <input
                    id="crop-local-name"
                    type="text"
                    value={cropLocalName}
                    onChange={(event) => setCropLocalName(event.target.value)}
                    placeholder="Optional"
                    autoComplete="off"
                    disabled={cropSaving}
                  />
                </div>
                <div className="field">
                  <label htmlFor="crop-unit">Unit of measure</label>
                  <input
                    id="crop-unit"
                    type="text"
                    value={cropUnit}
                    onChange={(event) => setCropUnit(event.target.value)}
                    placeholder="Default from catalog, for example KG"
                    autoComplete="off"
                    disabled={cropSaving}
                  />
                </div>
              </div>
              <div className="create-footer">
                <button type="submit" className="btn btn-primary" disabled={cropSaving}>
                  {cropSaving ? "Saving…" : "Configure crop"}
                </button>
              </div>
            </form>
          )}
        </div>
      </section>
    </>
  );
}
