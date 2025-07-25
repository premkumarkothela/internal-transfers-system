
document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("loginForm");

  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const email = form.email.value;
    const password = form.password.value;

    try {
      const res = await fetch("http://localhost:8000/api/user/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password })
      });

      const result = await res.json();

      if (res.ok) {
        // ✅ Save tokens securely
        localStorage.setItem("accessToken", result.payload.accessToken);
        localStorage.setItem("refreshToken", result.payload.refreshToken);
        localStorage.setItem("email", email);

        // ✅ Redirect to home
        window.location.href = "home.html";
      } else {
        document.getElementById("responseMsg").innerText = result?.responseCodes?.[0]?.message || "Login failed.";
      }
    } catch (err) {
      document.getElementById("responseMsg").innerText = "Server error. Please try again.";
    }
  });
});
