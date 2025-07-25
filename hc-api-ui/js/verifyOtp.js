


document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("otpForm");
  const responseMsg = document.getElementById("responseMsg");

  //  Get query params (email & message)
  const params = new URLSearchParams(window.location.search);
  const email = params.get("email");
  const message = params.get("message");

  //  Set values in the DOM
  document.getElementById("emailDisplay").innerText = email || "";
  document.getElementById("otpInfo").innerText = decodeURIComponent(message || "");

  //  Save email for submission
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const otp = form.otp.value;

    const res = await fetch("http://localhost:8000/api/user/verifyOtp", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, otp })
    });

    const result = await res.json();
    if (res.ok) {
      localStorage.setItem("email", email);  // store before navigating
      window.location.href = "register.html";
    } else {
      responseMsg.innerText = result.error || "Invalid OTP.";
    }
  });
});
