// Both book-page uploads return JSON for XHR. Delegate because linking a
// recording replaces the Audiobookshelf form without a page load.
document.addEventListener("submit", (e) => {
  const form = e.target;
  if (!form.matches("[data-audiobook-upload], [data-transcript-upload]")) return;
  const bar = form.querySelector("[data-upload-progress]");
  const status = form.querySelector(".uploadstatus");
  const button = form.querySelector("button[type=submit]");
  const input = form.querySelector("input[type=file]");
  if (!input?.files?.length) return;
  e.preventDefault();
  const xhr = new XMLHttpRequest();
  xhr.open("POST", form.action);
  xhr.setRequestHeader("Accept", "application/json");
  xhr.responseType = "json";
  button.disabled = true;
  const data = new FormData(form);
  input.disabled = true;
  status.classList.remove("error");
  status.textContent = "Uploading…";
  bar.hidden = false;
  bar.value = 0;
  xhr.upload.addEventListener("progress", (ev) => {
    if (!ev.lengthComputable) return;
    const pct = Math.round((ev.loaded / ev.total) * 100);
    bar.value = pct;
    status.textContent = pct < 100 ? "Uploading… " + pct + "%" : "Checking the file…";
  });
  const fail = (text) => {
    input.disabled = false;
    button.disabled = false;
    status.classList.add("error");
    bar.hidden = true;
    status.textContent = text;
  };
  xhr.addEventListener("load", () => {
    const body = xhr.response || {};
    if (xhr.status >= 200 && xhr.status < 300 && body.ok) {
      const url = new URL(location.href);
      const provider = form.dataset.transcriptUpload;
      url.search = "";
      url.searchParams.set("tab", provider || "local");
      if (body.notice) url.searchParams.set("notice", body.notice);
      url.hash = provider ? "audiobook" : "listen";
      status.textContent = body.notice || "Uploaded.";
      if (url.href === location.href) location.reload();
      else location.replace(url.href);
      return;
    }
    fail(body.error || "The upload failed (the server answered " + xhr.status + ").");
  });
  xhr.addEventListener("error", () => fail("The upload was interrupted. Check your connection and try again."));
  xhr.send(data);
});
