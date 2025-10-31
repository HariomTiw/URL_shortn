const form = document.getElementById("shortenForm");
const resultDiv = document.getElementById("result");
const shortUrlLink = document.getElementById("shortUrl");

form.addEventListener("submit", async (e) => {
  e.preventDefault();

  const originalUrl = document.getElementById("originalUrl").value;

  const response = await fetch("/shorten", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ original_url: originalUrl }),
  });

  const data = await response.json();

  if (data.short_url) {
    shortUrlLink.href = data.short_url;
    shortUrlLink.textContent = data.short_url;
    resultDiv.classList.remove("hidden");
  } else {
    resultDiv.innerHTML = `<p style="color:red;">Error: ${data.error}</p>`;
    resultDiv.classList.remove("hidden");
  }
});
