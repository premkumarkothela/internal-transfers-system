document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("registerForm");
  const email = localStorage.getItem("email");

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const name = form.name.value;
    const password = form.password.value;

    const res = await fetch("http://localhost:8000/api/user/register", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, name, password })
    });
    localStorage.setItem("email", email);
    const result = await res.json();
    if (res.ok) {

      // before calling home.html ...cal to login api to get the tokens and keep it in the local storage
      window.location.href = "home.html";
    } else {
      document.getElementById("responseMsg").innerText = result.error;
    }
  });
});
